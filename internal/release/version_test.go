package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hiedra/internal/update"
)

// setVersion must reach every copy of the version in the real build files.
func TestSetVersion(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	for _, f := range versionFiles() {
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		os.MkdirAll(filepath.Join(tmp, filepath.Dir(f)), 0o755)
		os.WriteFile(filepath.Join(tmp, f), b, 0o644)
	}
	t.Chdir(tmp)

	cfg, _ := os.ReadFile(configFile)
	old := update.ConfigVersion(cfg)
	if err := setVersion(cfg, "9.8.7"); err != nil {
		t.Fatal(err)
	}
	cfg, _ = os.ReadFile(configFile)
	if v := update.ConfigVersion(cfg); v != "9.8.7" {
		t.Errorf("config.yml version = %q", v)
	}
	want := map[string]int{ // occurrences of the new version per file
		"build/darwin/Info.plist":          2,
		"build/darwin/Info.dev.plist":      2,
		"build/windows/info.json":          2,
		"build/windows/wails.exe.manifest": 1,
	}
	for f, n := range want {
		b, _ := os.ReadFile(f)
		if got := strings.Count(string(b), "9.8.7"); got != n {
			t.Errorf("%s: %d copies of the new version, want %d", f, got, n)
		}
		if strings.Contains(string(b), ">"+old+"<") || strings.Contains(string(b), `"`+old+`"`) {
			t.Errorf("%s still has the old version %s", f, old)
		}
	}
	if b, _ := os.ReadFile("build/windows/wails.exe.manifest"); !strings.Contains(string(b), `version="9.8.7.0"`) {
		t.Error("the manifest needs a four-part version")
	}
}
