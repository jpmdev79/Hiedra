package update

import (
	"os"
	"strings"
	"testing"
)

func TestConfigVersion(t *testing.T) {
	cfg := []byte("version: '3'\n\ninfo:\n  productName: \"Hiedra\"\n  version: \"2.5.0\" # The application version\n")
	if v := ConfigVersion(cfg); v != "2.5.0" {
		t.Fatalf("ConfigVersion = %q", v)
	}
	out := SetConfigVersion(cfg, "2.6.0")
	if v := ConfigVersion(out); v != "2.6.0" {
		t.Fatalf("after SetConfigVersion: %q", v)
	}
	if !strings.HasPrefix(string(out), "version: '3'\n") || !strings.Contains(string(out), "# The application version") {
		t.Errorf("SetConfigVersion changed more than the version:\n%s", out)
	}
}

func TestRepositoryConfigHasVersion(t *testing.T) {
	cfg, err := os.ReadFile("../../build/config.yml")
	if err != nil {
		t.Fatal(err)
	}
	if ConfigVersion(cfg) == "" {
		t.Fatal("build/config.yml has no info.version")
	}
}
