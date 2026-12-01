package utils

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestResolveProviderFromName(t *testing.T) {
	pc, err := resolveProvider(json.RawMessage(`"gelbooru"`), nil)
	if err != nil {
		t.Fatal(err)
	}
	if pc.Name != "gelbooru" || pc.BaseURL != "https://gelbooru.com" || pc.ImageField != "file_url" {
		t.Fatalf("unexpected preset: %+v", pc)
	}

	pc, err = resolveProvider(json.RawMessage(`"nope"`), nil)
	if err == nil || !strings.Contains(err.Error(), "unknown provider") {
		t.Fatalf("error = %v", err)
	}
	if pc != nil {
		t.Fatalf("provider = %+v", pc)
	}
}

func TestResolveProviderFromObjectAndOverrides(t *testing.T) {
	raw := json.RawMessage(`{"name":"danbooru","baseUrl":"https://example.org","apiPath":"/api.json","imageField":"img","idField":"id","tagsField":"tags","nesting":"posts","postUrlTemplate":"/p/{id}"}`)
	overrides := map[string]string{
		"baseUrl": "https://override.example",
		"apiKey":  "secret",
		"apiUser": "user",
	}

	pc, err := resolveProvider(raw, overrides)
	if err != nil {
		t.Fatal(err)
	}
	if pc.BaseURL != "https://override.example" || pc.APIKey != "secret" || pc.APIUser != "user" {
		t.Fatalf("overrides not applied: %+v", pc)
	}
	if pc.ImageField != "img" || pc.Nesting != "posts" || pc.TagsField != "tags" || pc.IDField != "id" {
		t.Fatalf("object fields lost: %+v", pc)
	}
}

func TestResolveProviderErrors(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"no baseUrl", `{"apiPath":"/x","imageField":"url"}`, "baseUrl is required"},
		{"no apiPath", `{"baseUrl":"https://x","imageField":"url"}`, "apiPath is required"},
		{"no imageField", `{"baseUrl":"https://x","apiPath":"/x"}`, "imageField is required"},
		{"bad raw", `[]`, "invalid provider config"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := resolveProvider(json.RawMessage(tc.raw), nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestValidateProviderDefaults(t *testing.T) {
	pc := ProviderConfig{BaseURL: "https://x", APIPath: "/x", ImageField: "url"}
	if err := validateProvider(&pc); err != nil {
		t.Fatal(err)
	}
	if pc.IDField != "id" || pc.TagsField != "tags" {
		t.Fatalf("defaults not applied: %+v", pc)
	}
}

func TestBuildAPIURL(t *testing.T) {
	pc := &ProviderConfig{
		BaseURL: "https://example.com",
		APIPath: "/posts.json",
		APIKey:  "key",
		APIUser: "user",
	}

	got, err := url.Parse(buildAPIURL(pc, []string{"rating:s", "cat ears"}, 25))
	if err != nil {
		t.Fatal(err)
	}
	if got.Scheme != "https" || got.Host != "example.com" || got.Path != "/posts.json" {
		t.Fatalf("unexpected URL: %s", got)
	}
	q := got.Query()
	if q.Get("tags") != "rating:s cat ears" || q.Get("limit") != "25" {
		t.Fatalf("query = %v", q)
	}
	if q.Get("api_key") != "key" || q.Get("login") != "user" {
		t.Fatalf("auth query = %v", q)
	}

	root := &ProviderConfig{BaseURL: "https://example.com/api/", APIPath: "posts.json"}
	gotURL, err := url.Parse(buildAPIURL(root, nil, 0))
	if err != nil {
		t.Fatal(err)
	}
	if gotURL.Path != "/api/posts.json" || gotURL.Query().Get("tags") != "" || gotURL.Query().Get("limit") != "0" {
		t.Fatalf("unexpected URL: %s", gotURL)
	}
}

func TestFetchPostsPlainAndNested(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("tags") != "cat" || r.URL.Query().Get("limit") != "2" {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		if r.Header.Get("User-Agent") != "konawalls/1.0" {
			t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":7,"tags":"cat cute","file_url":"https://img/7.jpg"},{"id":8,"tags":"cat","file_url":""}]`))
	}))
	defer server.Close()

	pc := &ProviderConfig{
		BaseURL:         server.URL,
		APIPath:         "/posts.json",
		ImageField:      "file_url",
		IDField:         "id",
		TagsField:       "tags",
		PostURLTemplate: "/posts/{id}",
	}
	posts, err := FetchPosts(pc, []string{"cat"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("posts = %+v", posts)
	}
	want := Post{ID: 7, Tags: "cat cute", ImageURL: "https://img/7.jpg", PostURL: server.URL + "/posts/7"}
	if posts[0] != want {
		t.Fatalf("post = %+v, want %+v", posts[0], want)
	}
}

func TestFetchPostsWithNestingAndCustomFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"posts":[{"post_id":11,"tag_string":"cat","file_url":"https://img/11.png"}]}`))
	}))
	defer server.Close()

	pc := &ProviderConfig{
		BaseURL:    server.URL,
		APIPath:    "/api",
		ImageField: "file_url",
		IDField:    "post_id",
		TagsField:  "tag_string",
		Nesting:    "posts",
	}
	posts, err := FetchPosts(pc, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 || posts[0].ID != 11 || posts[0].ImageURL != "https://img/11.png" {
		t.Fatalf("posts = %+v", posts)
	}
}

func TestFetchPostsErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bad-status":
			http.Error(w, "nope", http.StatusInternalServerError)
		case "/bad-json":
			_, _ = w.Write([]byte("{oops"))
		case "/bad-nesting":
			_, _ = w.Write([]byte(`{"posts":"not an array"}`))
		case "/no-field":
			_, _ = w.Write([]byte(`{"other":[]}`))
		default:
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	defer server.Close()

	cases := []struct {
		path    string
		nesting string
		want    string
	}{
		{"/bad-status", "", "server returned"},
		{"/bad-json", "", "json error"},
		{"/bad-nesting", "posts", `field "posts" is not an array`},
		{"/no-field", "posts", `field "posts" is not an array`},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			pc := &ProviderConfig{BaseURL: server.URL, APIPath: tc.path, ImageField: "file_url", Nesting: tc.nesting}
			_, err := FetchPosts(pc, nil, 1)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestResolveDefaultNames(t *testing.T) {
	providers := map[string]ProviderConfig{"a": {}, "b": {}, "c": {}}
	cases := []struct {
		raw  string
		want []string
	}{
		{``, []string{"a", "b", "c"}},
		{`"b"`, []string{"b"}},
		{`["c","a"]`, []string{"c", "a"}},
		{`["a","missing"]`, []string{"a"}},
		{`"missing"`, nil},
		{`123`, nil},
	}
	for _, tc := range cases {
		got := resolveDefaultNames(json.RawMessage(tc.raw), providers)
		if !slices.Equal(got, tc.want) && !sameSet(got, tc.want) {
			t.Errorf("raw %q: got %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		found := false
		for _, y := range b {
			if x == y {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func TestResolveActiveProvider(t *testing.T) {
	cfg := &Config{
		Provider: json.RawMessage(`"test"`),
		Providers: map[string]ProviderConfig{
			"test": {
				Name:       "danbooru",
				BaseURL:    "https://config.example",
				APIPath:    "/posts.json",
				ImageField: "file_url",
				Tags:       []string{"config-tag"},
				Limit:      12,
			},
		},
		Tags:  []string{"global"},
		Limit: 100,
	}

	pc, tags, limit, err := ResolveActiveProvider(cfg, "", map[string]string{"apiKey": "k"})
	if err != nil {
		t.Fatal(err)
	}
	if pc.Name != "danbooru" || pc.BaseURL != "https://config.example" || pc.APIKey != "k" {
		t.Fatalf("provider = %+v", pc)
	}
	if !slices.Equal(tags, []string{"config-tag"}) || limit != 12 {
		t.Fatalf("tags = %v, limit = %d", tags, limit)
	}

	pc, tags, limit, err = ResolveActiveProvider(cfg, "test", nil)
	if err != nil {
		t.Fatal(err)
	}
	if pc.Name != "danbooru" || !slices.Equal(tags, []string{"config-tag"}) || limit != 12 {
		t.Fatalf("provider = %+v, tags = %v, limit = %d", pc, tags, limit)
	}

	if _, _, _, err := ResolveActiveProvider(cfg, "missing", nil); err == nil {
		t.Fatal("expected unknown provider error")
	}

	plain := &Config{Provider: json.RawMessage(`"safebooru"`), Tags: []string{"x"}, Limit: 9}
	pc, tags, limit, err = ResolveActiveProvider(plain, "konachan", nil)
	if err != nil {
		t.Fatal(err)
	}
	if pc.Name != "konachan" || !slices.Equal(tags, []string{"x"}) || limit != 9 {
		t.Fatalf("provider = %+v, tags = %v, limit = %d", pc, tags, limit)
	}

	bad := &Config{Provider: json.RawMessage(`"unknown"`)}
	if _, _, _, err := ResolveActiveProvider(bad, "", nil); err == nil {
		t.Fatal("expected unknown preset error")
	}
}

func TestResolveLabeledProviderInheritsPreset(t *testing.T) {
	pc, tags, limit, err := resolveLabeledProvider("yandere", &ProviderConfig{}, []string{"global"}, 50, nil)
	if err != nil {
		t.Fatal(err)
	}
	if pc.BaseURL != "https://yande.re" || pc.ImageField != "jpeg_url" {
		t.Fatalf("preset not inherited: %+v", pc)
	}
	if !slices.Equal(tags, []string{"global"}) || limit != 50 {
		t.Fatalf("tags = %v, limit = %d", tags, limit)
	}

	pc, tags, limit, err = resolveLabeledProvider("yandere", &ProviderConfig{Tags: []string{"s"}, Limit: 3}, []string{"global"}, 50, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(tags, []string{"s"}) || limit != 3 {
		t.Fatalf("tags = %v, limit = %d", tags, limit)
	}
}
