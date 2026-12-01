package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRunDispatch(t *testing.T) {
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })

	tests := []struct {
		name string
		args []string
		want int
	}{
		{"help", nil, 0},
		{"version", []string{"version"}, 0},
		{"unknown command", []string{"nope"}, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			os.Args = append([]string{"konawalls"}, tc.args...)
			if got := run(); got != tc.want {
				t.Fatalf("run() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestRunGetReturnsConfigError(t *testing.T) {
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
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte("{bad json"), 0644); err != nil {
		t.Fatal(err)
	}

	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })
	os.Args = []string{"konawalls", "get"}

	if runtime.GOOS == "windows" && os.Getenv("APPDATA") == "" {
		t.Skip("APPDATA is required on Windows")
	}
	if got := run(); got != 1 {
		t.Fatalf("run() = %d, want 1", got)
	}
}
