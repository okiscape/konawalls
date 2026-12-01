package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Config struct {
	Provider     json.RawMessage           `json:"defaultProvider,omitempty"`
	Providers    map[string]ProviderConfig `json:"providers,omitempty"`
	Default      json.RawMessage           `json:"default,omitempty"`
	Tags         []string                  `json:"tags,omitempty"`
	SavePath     string                    `json:"savePath"`
	Limit        int                       `json:"limit"`
	ExecuteAfter *string                   `json:"executeAfter"`
}

func getConfigPath() (string, error) {
	if runtime.GOOS == "windows" {
		configDir, err := os.UserConfigDir()
		if err == nil {
			return filepath.Join(configDir, "konawalls", "config.json"), nil
		}
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "konawalls", "config.json"), nil
}

// ExpandPath resolves the leading ~ from config values for both slash styles.
func ExpandPath(p string) string {
	if p == "~" {
		home, err := os.UserHomeDir()
		if err == nil {
			return home
		}
		return p
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func defaultSavePath(configPath string) string {
	if runtime.GOOS == "windows" {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, "Pictures")
		}
	}
	return filepath.Join(filepath.Dir(configPath), "downloads")
}

// ImageFileName extracts a safe file name from an image URL. URL paths use
// forward slashes and may contain query strings, which are not valid in
// Windows file names.
func ImageFileName(rawURL string) string {
	rawPath := rawURL
	if u, err := url.Parse(rawURL); err == nil {
		rawPath = u.Path
	}
	if strings.HasSuffix(rawPath, "/") {
		return "wallpaper"
	}
	base := path.Base(rawPath)
	if decoded, err := url.PathUnescape(base); err == nil {
		base = decoded
	}
	base = strings.TrimSpace(base)
	base = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, base)
	if base == "" || base == "." || base == "/" {
		return "wallpaper"
	}
	return base
}

func LoadConfig() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, fmt.Errorf("Cannot receive home directory: %w", err)
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fmt.Println("Config was not found, using default")

		defaultConfig := Config{
			Providers: map[string]ProviderConfig{
				"konachan": {
					Tags: []string{"konata_izumi", "s"},
				},
				"safebooru": {
					Tags: []string{"konata_izumi"},
				},
			},
			Default:  json.RawMessage(`["konachan", "safebooru"]`),
			Tags:     []string{"konata_izumi"},
			Limit:    100,
			SavePath: defaultSavePath(configPath),
		}

		err := os.MkdirAll(filepath.Dir(configPath), 0755)
		if err != nil {
			return nil, fmt.Errorf("Cannot create config directory: %w", err)
		}

		file, err := os.Create(configPath)
		if err != nil {
			return nil, fmt.Errorf("Cannot create config file: %w", err)
		}
		defer file.Close()

		encoder := json.NewEncoder(file)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(&defaultConfig); err != nil {
			return nil, fmt.Errorf("Cannot create config file: %w", err)
		}

		return &defaultConfig, nil
	}

	file, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg Config
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return nil, fmt.Errorf("Error occured while JSON parsing: %w", err)
	}

	if len(cfg.Providers) == 0 && len(cfg.Provider) == 0 {
		cfg.Provider = json.RawMessage(`"konachan"`)
	}

	cfg.SavePath = ExpandPath(cfg.SavePath)
	if cfg.SavePath == "" {
		cfg.SavePath = defaultSavePath(configPath)
	}

	return &cfg, nil
}

func DownloadFile(url string, savePath string) (string, error) {
	var finalFilePath string

	ext := filepath.Ext(savePath)

	if ext != "" {
		finalFilePath = savePath

		dir := filepath.Dir(savePath)

		if err := os.MkdirAll(dir, 0755); err != nil {
			return "", fmt.Errorf("cannot create directory: %w", err)
		}
	} else {
		if err := os.MkdirAll(savePath, 0755); err != nil {
			return "", fmt.Errorf("cannot create directory: %w", err)
		}
		fileName := ImageFileName(url)
		finalFilePath = filepath.Join(savePath, fileName)
	}

	client := http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("invalid request: %w", err)
	}
	req.Header.Set("User-Agent", "konawalls")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("server isn't ok: %s", resp.Status)
	}

	out, err := os.Create(finalFilePath)
	if err != nil {
		return "", fmt.Errorf("cannot create file: %w", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return "", fmt.Errorf("error while writing: %w", err)
	}

	return finalFilePath, nil
}
