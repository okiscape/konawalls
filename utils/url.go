package utils

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
)

var imageExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".gif":  true,
	".bmp":  true,
	".avif": true,
	".jxl":  true,
}

var hostAliases = map[string]string{
	"konachan.com":       "konachan",
	"konachan.net":       "konachan",
	"yande.re":           "yandere",
	"danbooru.donmai.us": "danbooru",
	"safebooru.org":      "safebooru",
	"gelbooru.com":       "gelbooru",
}

var fallbackIDPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^/post/show/(\d+)(?:/.*)?$`),
	regexp.MustCompile(`(?i)^/posts/(\d+)(?:\.[a-z0-9]+)?/?$`),
}

func LooksLikeImageURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Path == "" {
		return false
	}
	ext := strings.ToLower(path.Ext(parsed.Path))
	return imageExts[ext]
}

func MatchPostURL(raw string, cfg *Config, providerFlag string, overrides map[string]string) (*ProviderConfig, int, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, 0, fmt.Errorf("invalid URL: %s", raw)
	}

	candidates, err := urlProviderCandidates(cfg, parsed, providerFlag, overrides)
	if err != nil {
		return nil, 0, err
	}

	host := normalizeHost(parsed.Host)
	var hostMatched *ProviderConfig
	for _, pc := range candidates {
		if !hostMatchesProvider(host, pc) {
			continue
		}
		hostMatched = pc
		if id, ok := extractPostID(parsed, pc.PostURLTemplate); ok {
			applyURLOrigin(pc, parsed)
			return pc, id, nil
		}
		if id, ok := extractPostIDFallback(parsed); ok {
			applyURLOrigin(pc, parsed)
			return pc, id, nil
		}
	}

	if hostMatched != nil {
		return nil, 0, fmt.Errorf("could not extract post id from URL for provider %s", hostMatched.Name)
	}
	return nil, 0, fmt.Errorf("no supported provider for %s", parsed.Host)
}

func ResolveWallpaperFromURL(raw string, cfg *Config, providerFlag string, overrides map[string]string) (*Post, error) {
	if LooksLikeImageURL(raw) {
		return &Post{ImageURL: raw}, nil
	}

	pc, id, err := MatchPostURL(raw, cfg, providerFlag, overrides)
	if err != nil {
		return nil, err
	}

	post, err := FetchPostByID(pc, id)
	if err != nil {
		return nil, err
	}
	if post.PostURL == "" {
		post.PostURL = raw
	}
	return post, nil
}

func applyURLOrigin(pc *ProviderConfig, u *url.URL) {
	pc.BaseURL = u.Scheme + "://" + u.Host
}

func hostMatchesProvider(host string, pc *ProviderConfig) bool {
	base, err := url.Parse(pc.BaseURL)
	if err != nil || base.Host == "" {
		return false
	}
	if normalizeHost(base.Host) == host {
		return true
	}
	if alias, ok := hostAliases[host]; ok && alias == pc.Name {
		return true
	}
	return false
}

func normalizeHost(host string) string {
	host = strings.ToLower(host)
	if h, _, ok := strings.Cut(host, ":"); ok {
		host = h
	}
	return strings.TrimPrefix(host, "www.")
}

func urlProviderCandidates(cfg *Config, u *url.URL, providerFlag string, overrides map[string]string) ([]*ProviderConfig, error) {
	host := normalizeHost(u.Host)

	if providerFlag != "" {
		pc, _, _, err := ResolveActiveProvider(cfg, providerFlag, overrides)
		if err != nil {
			if preset, ok := providerPresets[providerFlag]; ok {
				pc := preset
				applyOverrides(&pc, overrides)
				return []*ProviderConfig{&pc}, nil
			}
			return nil, err
		}
		return []*ProviderConfig{pc}, nil
	}

	seen := map[string]bool{}
	var out []*ProviderConfig

	add := func(pc ProviderConfig) {
		key := pc.Name + "|" + pc.BaseURL
		if seen[key] {
			return
		}
		seen[key] = true
		cp := pc
		out = append(out, &cp)
	}

	if cfg != nil && len(cfg.Providers) > 0 {
		for name := range cfg.Providers {
			pc, _, _, err := ResolveActiveProvider(cfg, name, overrides)
			if err != nil {
				continue
			}
			add(*pc)
		}
	}

	if alias, ok := hostAliases[host]; ok {
		if preset, ok := providerPresets[alias]; ok {
			pc := preset
			applyOverrides(&pc, overrides)
			add(pc)
		}
	}

	for _, preset := range providerPresets {
		pc := preset
		applyOverrides(&pc, overrides)
		add(pc)
	}

	return out, nil
}

func extractPostID(u *url.URL, template string) (int, bool) {
	if template == "" {
		return 0, false
	}

	tmplPath := template
	tmplQuery := ""
	if i := strings.Index(template, "?"); i >= 0 {
		tmplPath = template[:i]
		tmplQuery = template[i+1:]
	}

	if strings.Contains(tmplPath, "{id}") {
		pat := regexp.QuoteMeta(tmplPath)
		pat = strings.ReplaceAll(pat, regexp.QuoteMeta("{id}"), `(\d+)`)
		re, err := regexp.Compile("(?i)^" + pat + `(?:\.[a-z0-9]+)?(?:/.*)?$`)
		if err != nil {
			return 0, false
		}
		m := re.FindStringSubmatch(u.Path)
		if len(m) < 2 {
			return 0, false
		}
		id, err := strconv.Atoi(m[1])
		return id, err == nil && id > 0
	}

	if strings.Contains(tmplQuery, "{id}") {
		if u.Path != tmplPath && !strings.EqualFold(u.Path, tmplPath) {
			return 0, false
		}
		vals, err := url.ParseQuery(strings.ReplaceAll(tmplQuery, "{id}", "0"))
		if err != nil {
			return 0, false
		}
		idKey := ""
		for k, v := range vals {
			if len(v) == 1 && v[0] == "0" && strings.Contains(tmplQuery, k+"={id}") {
				idKey = k
				continue
			}
			if u.Query().Get(k) != v[0] {
				return 0, false
			}
		}
		if idKey == "" {
			for k := range vals {
				if strings.Contains(tmplQuery, k+"={id}") {
					idKey = k
					break
				}
			}
		}
		if idKey == "" {
			return 0, false
		}
		id, err := strconv.Atoi(u.Query().Get(idKey))
		return id, err == nil && id > 0
	}

	return 0, false
}

func extractPostIDFallback(u *url.URL) (int, bool) {
	for _, re := range fallbackIDPatterns {
		m := re.FindStringSubmatch(u.Path)
		if len(m) >= 2 {
			id, err := strconv.Atoi(m[1])
			if err == nil && id > 0 {
				return id, true
			}
		}
	}
	if idStr := u.Query().Get("id"); idStr != "" {
		page := u.Query().Get("page")
		s := u.Query().Get("s")
		if page == "post" || s == "view" {
			id, err := strconv.Atoi(idStr)
			return id, err == nil && id > 0
		}
	}
	return 0, false
}
