package entrypoint

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func setupConfig(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	configDir = filepath.Join(configDir, "konawalls")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(configDir, "config.json")
}

func writeConfig(t *testing.T, path string, cfg map[string]any) {
	t.Helper()
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func testProvider(baseURL string) map[string]any {
	return map[string]any{
		"name":            "danbooru",
		"baseUrl":         baseURL,
		"apiPath":         "/posts.json",
		"imageField":      "file_url",
		"idField":         "id",
		"tagsField":       "tag_string",
		"nesting":         "posts",
		"postUrlTemplate": "/posts/{id}",
		"limit":           2,
	}
}

func TestGetEndToEnd(t *testing.T) {
	configPath := setupConfig(t)
	saveDir := filepath.Join(t.TempDir(), "walls")
	marker := filepath.Join(t.TempDir(), "after.txt")

	var after string
	if runtime.GOOS == "windows" {
		after = fmt.Sprintf(`echo %%KONAWALL_PATH%% > "%s"`, filepath.ToSlash(marker))
	} else {
		after = fmt.Sprintf(`printf '%%s' "$KONAWALL_PATH" > "%s"`, marker)
	}

	var server *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/posts.json", func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("tags"); got != "test cat" {
			t.Errorf("tags query = %q", got)
		}
		if got := r.URL.Query().Get("limit"); got != "2" {
			t.Errorf("limit query = %q", got)
		}
		payload := map[string]any{
			"posts": []map[string]any{{
				"id":         42,
				"tag_string": "test cat",
				"file_url":   server.URL + "/pics/image%20one.jpg?token=abc",
			}},
		}
		data, _ := json.Marshal(payload)
		_, _ = w.Write(data)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "image one.jpg") {
			_, _ = w.Write([]byte("fake-image"))
			return
		}
		http.NotFound(w, r)
	})
	server = httptest.NewServer(mux)
	defer server.Close()

	writeConfig(t, configPath, map[string]any{
		"tags":            []string{"test"},
		"limit":           5,
		"savePath":        filepath.Join(t.TempDir(), "unused"),
		"executeAfter":    after,
		"defaultProvider": "test",
		"providers":       map[string]any{"test": testProvider(server.URL)},
	})

	if code := Get([]string{"--tags", "test,cat", "--limit", "2", "--save-path", saveDir}); code != 0 {
		t.Fatalf("Get returned %d", code)
	}

	wallpaper := filepath.Join(saveDir, "image one.jpg")
	data, err := os.ReadFile(wallpaper)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "fake-image" {
		t.Fatalf("wallpaper content = %q", data)
	}

	data, err = os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(data)); got != wallpaper {
		t.Fatalf("KONAWALL_PATH = %q, want %q", got, wallpaper)
	}
}

func TestGetErrorPaths(t *testing.T) {
	cases := []struct {
		name     string
		posts    string
		status   int
		provider map[string]any
	}{
		{"no posts", `{"posts":[]}`, http.StatusOK, nil},
		{"fetch error", ``, http.StatusInternalServerError, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			configPath := setupConfig(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.posts))
			}))
			defer server.Close()

			pc := tc.provider
			if pc == nil {
				pc = testProvider(server.URL)
			}
			writeConfig(t, configPath, map[string]any{
				"savePath":        t.TempDir(),
				"defaultProvider": "test",
				"providers":       map[string]any{"test": pc},
			})
			if code := Get([]string{"--save-path", t.TempDir()}); code != 1 {
				t.Fatalf("Get returned %d, want 1", code)
			}
		})
	}
}

func TestGetProviderError(t *testing.T) {
	configPath := setupConfig(t)
	writeConfig(t, configPath, map[string]any{
		"savePath":        t.TempDir(),
		"defaultProvider": "unknown",
	})
	if code := Get(nil); code != 1 {
		t.Fatalf("Get returned %d, want 1", code)
	}
}
