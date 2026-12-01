package utils

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func isolateHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("APPDATA", filepath.Join(dir, "AppData", "Roaming"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	return dir
}

func TestGetConfigPath(t *testing.T) {
	home := isolateHome(t)

	got, err := getConfigPath()
	if err != nil {
		t.Fatal(err)
	}

	if runtime.GOOS == "windows" {
		want := filepath.Join(home, "AppData", "Roaming", "konawalls", "config.json")
		if got != want {
			t.Fatalf("config path = %q, want %q", got, want)
		}
	} else {
		want := filepath.Join(home, ".config", "konawalls", "config.json")
		if got != want {
			t.Fatalf("config path = %q, want %q", got, want)
		}
	}
}

func TestLoadConfigCreatesDefault(t *testing.T) {
	isolateHome(t)

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Limit != 100 || len(cfg.Tags) != 1 || cfg.Tags[0] != "konata_izumi" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if len(cfg.Providers) != 2 || cfg.Providers["konachan"].Name != "" {
		t.Fatalf("unexpected providers: %+v", cfg.Providers)
	}
	if cfg.ExecuteAfter != nil {
		t.Fatalf("ExecuteAfter = %v, want nil", *cfg.ExecuteAfter)
	}

	wantSavePath := filepath.Join(filepath.Dir(mustConfigPath(t)), "downloads")
	if runtime.GOOS == "windows" {
		home, _ := os.UserHomeDir()
		wantSavePath = filepath.Join(home, "Pictures")
	}
	if cfg.SavePath != wantSavePath {
		t.Fatalf("SavePath = %q, want %q", cfg.SavePath, wantSavePath)
	}

	if _, err := os.Stat(mustConfigPath(t)); err != nil {
		t.Fatalf("config file not created: %v", err)
	}

	reloaded, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Limit != cfg.Limit || reloaded.SavePath != cfg.SavePath {
		t.Fatalf("reloaded config differs: %+v", reloaded)
	}
}

func TestLoadConfigExistingAndExpansions(t *testing.T) {
	home := isolateHome(t)
	configPath := mustConfigPath(t)
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		t.Fatal(err)
	}

	content := `{"tags":["cat"],"limit":7,"savePath":"~/Pictures/walls","executeAfter":"echo hi","defaultProvider":"safebooru"}`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Limit != 7 || len(cfg.Tags) != 1 || cfg.Tags[0] != "cat" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if want := filepath.Join(home, "Pictures", "walls"); cfg.SavePath != want {
		t.Fatalf("SavePath = %q, want %q", cfg.SavePath, want)
	}
	if cfg.ExecuteAfter == nil || *cfg.ExecuteAfter != "echo hi" {
		t.Fatalf("ExecuteAfter = %v", cfg.ExecuteAfter)
	}

	pc, _, _, err := ResolveActiveProvider(cfg, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if pc.Name != "safebooru" || pc.BaseURL != providerPresets["safebooru"].BaseURL {
		t.Fatalf("unexpected provider: %+v", pc)
	}
}

func TestLoadConfigInvalidJSON(t *testing.T) {
	isolateHome(t)
	configPath := mustConfigPath(t)
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, []byte("{not json"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(); err == nil {
		t.Fatal("expected JSON error")
	}
}

func mustConfigPath(t *testing.T) string {
	t.Helper()
	p, err := getConfigPath()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestExpandPath(t *testing.T) {
	home := isolateHome(t)
	cases := map[string]string{
		"~/Pictures":      filepath.Join(home, "Pictures"),
		`~\Pictures`:      filepath.Join(home, "Pictures"),
		"~":               home,
		`C:\walls`:        `C:\walls`,
		"/tmp/wallpapers": "/tmp/wallpapers",
	}
	for in, want := range cases {
		if got := ExpandPath(in); got != want {
			t.Errorf("ExpandPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestImageFileName(t *testing.T) {
	cases := map[string]string{
		"https://example.com/a/b/image.jpg":           "image.jpg",
		"https://example.com/a/b/image.jpg?width=256": "image.jpg",
		"https://example.com/a/b/image%20one.jpg":     "image one.jpg",
		"https://example.com/a/b/?id=42":              "wallpaper",
		"https://example.com/a/b/image?.jpg":          "image",
		"https://example.com/a/b/image%3Fname.jpg":    "image_name.jpg",
		"": "wallpaper",
	}
	for in, want := range cases {
		if got := ImageFileName(in); got != want {
			t.Errorf("ImageFileName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDownloadFileIntoDirectory(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "konawalls" {
			t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
		}
		_, _ = w.Write([]byte("image-bytes"))
	}))
	defer server.Close()

	dir := filepath.Join(t.TempDir(), "nested", "walls")
	gotPath, err := DownloadFile(server.URL+"/pics/image%20one.jpg?token=abc", dir)
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.Join(dir, "image one.jpg")
	if gotPath != wantPath {
		t.Fatalf("path = %q, want %q", gotPath, wantPath)
	}
	data, err := os.ReadFile(gotPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "image-bytes" {
		t.Fatalf("content = %q", data)
	}
}

func TestDownloadFileIntoExplicitPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("explicit"))
	}))
	defer server.Close()

	target := filepath.Join(t.TempDir(), "sub", "wall.png")
	gotPath, err := DownloadFile(server.URL+"/original.jpg", target)
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != target {
		t.Fatalf("path = %q, want %q", gotPath, target)
	}
	data, _ := os.ReadFile(target)
	if string(data) != "explicit" {
		t.Fatalf("content = %q", data)
	}
}

func TestDownloadFileErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotFound)
	}))
	defer server.Close()

	if _, err := DownloadFile(server.URL+"/missing.jpg", t.TempDir()); err == nil {
		t.Fatal("expected status error")
	}
	if _, err := DownloadFile("://bad url", t.TempDir()); err == nil {
		t.Fatal("expected request error")
	}
}

func TestRunAfter(t *testing.T) {
	command := `echo hello`
	if runtime.GOOS == "windows" {
		command = `echo hello`
	}
	var stdout, stderr strings.Builder
	if err := RunAfter(command, &stdout, &stderr, nil); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(stdout.String()) != "hello" {
		t.Fatalf("stdout = %q, stderr = %q", stdout.String(), stderr.String())
	}

	marker := filepath.Join(t.TempDir(), "path.txt")
	if runtime.GOOS == "windows" {
		command = `echo %KONAWALL_PATH% > "` + filepath.ToSlash(marker) + `"`
	} else {
		command = `printf '%s' "$KONAWALL_PATH" > "` + marker + `"`
	}
	if err := RunAfter(command, &stdout, &stderr, []string{"KONAWALL_PATH=" + marker}); err != nil {
		t.Fatalf("RunAfter: %v (stderr=%q)", err, stderr.String())
	}
	data, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) != marker {
		t.Fatalf("KONAWALL_PATH = %q, want %q", strings.TrimSpace(string(data)), marker)
	}

	bad := "exit 7"
	var exitErr *exec.ExitError
	if err := RunAfter(bad, &stdout, &stderr, nil); !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 {
		t.Fatalf("error = %v, want exit code 7", err)
	}
}
