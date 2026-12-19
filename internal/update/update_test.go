package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"2.1.0", "2.0.0", true},
		{"v2.0.1", "2.0.0", true},
		{"2.0.0", "2.0.0", false},
		{"1.9.9", "2.0.0", false},
		{"2.10.0", "2.9.0", true}, // numeric, not lexical
		{"garbage", "2.0.0", false},
		{"2.0.0", "", true},
	} {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestLatest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"tag_name":"v2.1.0","body":"- Colores",
			"html_url":"https://github.com/x/releases/tag/v2.1.0",
			"assets":[
				{"name":"hiedra-linux-amd64","url":"https://api/1","browser_download_url":"https://a/direct"},
				{"name":"SHA256SUMS","browser_download_url":"https://a/sums"}]}`))
	}))
	defer srv.Close()
	r, err := Latest(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if r.Version != "2.1.0" || r.Notes != "- Colores" || r.URL != "https://github.com/x/releases/tag/v2.1.0" {
		t.Errorf("release = %+v", r)
	}
	if r.Assets["hiedra-linux-amd64"] != "https://a/direct" || r.Assets[SumsName] != "https://a/sums" {
		t.Errorf("assets = %v", r.Assets)
	}
}

func TestVerify(t *testing.T) {
	data := []byte("binary")
	sum := sha256.Sum256(data)
	sums := []byte(hex.EncodeToString(sum[:]) + "  hiedra-linux-amd64\n" + "00  other\n")
	if err := Verify(data, "hiedra-linux-amd64", sums); err != nil {
		t.Errorf("valid file rejected: %v", err)
	}
	if err := Verify([]byte("tampered"), "hiedra-linux-amd64", sums); err == nil {
		t.Error("tampered file accepted")
	}
	if err := Verify(data, "missing", sums); err == nil {
		t.Error("file without a sum accepted")
	}
}

func TestInstallUnixAndWindows(t *testing.T) {
	for _, goos := range []string{"linux", "windows"} {
		t.Run(goos, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "hiedra")
			os.WriteFile(target, []byte("old"), 0o755)
			if err := Install(goos, target, []byte("new")); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(target); string(b) != "new" {
				t.Errorf("target = %q", b)
			}
			if info, _ := os.Stat(target); info.Mode().Perm()&0o100 == 0 {
				t.Errorf("new binary is not executable: %v", info.Mode())
			}
			_, err := os.Stat(target + ".old")
			if goos == "windows" && err != nil {
				t.Error("windows keeps the running exe as .old until the next start")
			}
			Cleanup(target)
			entries, _ := os.ReadDir(dir)
			if len(entries) != 1 {
				t.Errorf("leftovers: %v", entries)
			}
		})
	}
}

func TestInstallBundle(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "Hiedra.app")
	os.MkdirAll(filepath.Join(target, "Contents", "MacOS"), 0o755)
	os.WriteFile(filepath.Join(target, "Contents", "MacOS", "hiedra"), []byte("old"), 0o755)

	// What `ditto -c -k --keepParent bin/Hiedra.app` produces: the
	// bundle (named after the build, not the install) at the top level.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	h := &zip.FileHeader{Name: "hiedra.app/Contents/MacOS/hiedra"}
	h.SetMode(0o755)
	w, _ := zw.CreateHeader(h)
	w.Write([]byte("new"))
	w, _ = zw.Create("hiedra.app/Contents/Info.plist")
	w.Write([]byte("<plist/>"))
	zw.Close()

	if err := Install("darwin", target, buf.Bytes()); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(target, "Contents", "MacOS", "hiedra")
	if b, _ := os.ReadFile(exe); string(b) != "new" {
		t.Errorf("executable = %q", b)
	}
	if info, _ := os.Stat(exe); info.Mode().Perm()&0o100 == 0 {
		t.Errorf("executable bit lost: %v", info.Mode())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("leftovers next to the bundle: %v", entries)
	}

	// A zip that escapes its folder is refused and the bundle kept.
	buf.Reset()
	zw = zip.NewWriter(&buf)
	w, _ = zw.Create("../evil")
	w.Write([]byte("x"))
	zw.Close()
	if err := Install("darwin", target, buf.Bytes()); err == nil {
		t.Error("zip slip accepted")
	}
	if _, err := os.Stat(exe); err != nil {
		t.Errorf("bundle lost after a failed update: %v", err)
	}
}

func TestTargetBundle(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "Hiedra.app", "Contents", "MacOS", "hiedra")
	os.MkdirAll(filepath.Dir(exe), 0o755)
	os.WriteFile(exe, nil, 0o755)
	got, err := Target(exe, "darwin")
	if err != nil || got != filepath.Join(dir, "Hiedra.app") {
		t.Errorf("Target = %q, %v", got, err)
	}
	if _, err := Target(exe, "linux"); err != nil {
		t.Error(err)
	}
}
