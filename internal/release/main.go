// Command release publishes a new Hiedra version on GitHub, so that the
// app's update check (internal/update) finds it:
//
//	GITHUB_TOKEN=github_pat_… go run ./internal/release 2.1.0
//
// GITHUB_TOKEN can also go in a .env file at the repository root
// (GITHUB_TOKEN=github_pat_…), which git ignores.
//
// It bumps the version (build/config.yml and its copies in the macOS and
// Windows metadata), commits and tags "Release vX.Y.Z", builds Linux and
// Windows with `wails3 build` (macOS is built by .github/workflows/macos.yml
// once the release is published, or pass a zip built on a Mac with -mac),
// writes SHA256SUMS, shows a summary and, once confirmed, creates a draft
// release with the files attached, pushes main and the tag and publishes
// the draft. If it stops before pushing, the draft, commit and tag are
// undone.
//
// The token needs "Contents: Read and write" on the repository (a
// fine-grained token). Run it from the repository root.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"hiedra/internal/update"
)

func main() {
	notesFile := flag.String("notes", "", "release notes (Markdown); default: commit subjects since the last tag")
	macZip := flag.String("mac", "", "hiedra-macos-universal.zip built on a Mac, to include")
	dryRun := flag.Bool("dry-run", false, "build and show the summary, then undo; publish nothing")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: GITHUB_TOKEN=… go run ./internal/release [-notes file] [-mac zip] [-dry-run] X.Y.Z")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(strings.TrimPrefix(flag.Arg(0), "v"), *notesFile, *macZip, *dryRun); err != nil {
		fmt.Fprintln(os.Stderr, "\nrelease:", err)
		os.Exit(1)
	}
}

const configFile = "build/config.yml"

// versionCopies are the files that repeat the version of build/config.yml,
// each with the pattern around it ($1 and $2 are kept).
var versionCopies = []struct {
	file string
	re   *regexp.Regexp
}{
	{"build/darwin/Info.plist", regexp.MustCompile(`(<key>CFBundle(?:Short)?Version(?:String)?</key>\s*<string>)[^<]*(</string>)`)},
	{"build/darwin/Info.dev.plist", regexp.MustCompile(`(<key>CFBundle(?:Short)?Version(?:String)?</key>\s*<string>)[^<]*(</string>)`)},
	{"build/windows/info.json", regexp.MustCompile(`("(?:file_version|ProductVersion)":\s*")[^"]*(")`)},
	{"build/windows/wails.exe.manifest", regexp.MustCompile(`(name="com\.wails\.Hiedra" version=")[^"]*(")`)},
}

// versionFiles lists build/config.yml and its copies.
func versionFiles() []string {
	files := []string{configFile}
	for _, c := range versionCopies {
		files = append(files, c.file)
	}
	return files
}

// setVersion writes version into build/config.yml and its copies.
func setVersion(cfg []byte, version string) error {
	if err := os.WriteFile(configFile, update.SetConfigVersion(cfg, version), 0o644); err != nil {
		return err
	}
	for _, c := range versionCopies {
		b, err := os.ReadFile(c.file)
		if err != nil {
			return err
		}
		if !c.re.Match(b) {
			return fmt.Errorf("%s: no version found to update", c.file)
		}
		v := version
		if strings.HasSuffix(c.file, ".manifest") {
			v += ".0" // Windows wants four numbers
		}
		if err := os.WriteFile(c.file, c.re.ReplaceAll(b, []byte("${1}"+v+"${2}")), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func run(version, notesFile, macZip string, dryRun bool) error {
	tag := "v" + version
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		token = dotEnv(".env")["GITHUB_TOKEN"]
	}
	if token == "" && !dryRun {
		return errors.New("GITHUB_TOKEN is not set, in the environment or in .env (a GitHub token with \"Contents: Read and write\" permission)")
	}

	// --- checks -----------------------------------------------------------
	cfg, err := os.ReadFile(configFile)
	if err != nil {
		return fmt.Errorf("run it from the repository root: %w", err)
	}
	current := update.ConfigVersion(cfg)
	if current == "" {
		return errors.New(configFile + " has no info.version")
	}
	if !update.Newer(version, current) {
		return fmt.Errorf("%s is not newer than the current version (%s)", version, current)
	}
	if b := out("git", "branch", "--show-current"); b != "main" {
		return fmt.Errorf("you must be on main (you are on %q)", b)
	}
	if s := out("git", "status", "--porcelain"); s != "" {
		return fmt.Errorf("there are uncommitted changes:\n%s", s)
	}
	if err := sh("git", "fetch", "-q", "origin", "main", "--tags"); err != nil {
		return err
	}
	if n := out("git", "rev-list", "--count", "HEAD..origin/main"); n != "0" {
		return fmt.Errorf("main is %s commits behind origin/main: pull first", n)
	}
	if out("git", "tag", "-l", tag) != "" {
		return fmt.Errorf("tag %s already exists", tag)
	}
	if macZip != "" {
		if _, err := os.Stat(macZip); err != nil {
			return err
		}
	}

	notes, err := releaseNotes(notesFile)
	if err != nil {
		return err
	}

	// --- prepare: version commit, tag, builds -------------------------------
	fmt.Printf("Preparing Hiedra %s (currently %s)…\n", version, current)
	prepared := false
	undo := func() {
		fmt.Println("Undoing the release commit and tag…")
		if prepared {
			sh("git", "tag", "-d", tag)
			sh("git", "reset", "-q", "--keep", "HEAD~1")
		} else {
			sh("git", append([]string{"checkout", "--"}, versionFiles()...)...)
		}
	}
	if err := setVersion(cfg, version); err != nil {
		undo()
		return err
	}
	if err := sh("git", append([]string{"commit", "-q", "-m", "Release " + tag, "--"}, versionFiles()...)...); err != nil {
		undo()
		return err
	}
	if err := sh("git", "tag", "-a", tag, "-m", "Hiedra "+version); err != nil {
		sh("git", "reset", "-q", "--keep", "HEAD~1")
		return err
	}
	prepared = true

	dir := filepath.Join("dist", tag)
	files, err := build(dir, macZip)
	if err != nil {
		undo()
		return err
	}

	// --- summary and confirmation -------------------------------------------
	fmt.Printf("\n── Hiedra %s ──────────────────────────────\n", version)
	for _, f := range files {
		info, _ := os.Stat(filepath.Join(dir, f))
		fmt.Printf("  %-28s %6.1f MB\n", f, float64(info.Size())/(1<<20))
	}
	if macZip == "" {
		fmt.Println("  (macOS: the \"macOS build\" GitHub workflow adds it a few minutes after publishing)")
	}
	fmt.Printf("\nNotes:\n%s\n\n", indent(notes))
	fmt.Println("This will:")
	fmt.Printf("  1. create release %s on GitHub as a draft and upload %d files to it\n", tag, len(files))
	fmt.Printf("  2. git push origin main %s\n", tag)
	fmt.Printf("  3. publish the draft\n")
	if dryRun {
		fmt.Printf("\n-dry-run: nothing is published. The files are left in %s.\n", dir)
		undo()
		return nil
	}
	fmt.Print("\nPublish? [y/N] ")
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
		undo()
		return errors.New("cancelled")
	}

	// --- publish ------------------------------------------------------------
	body, _ := json.Marshal(map[string]any{
		"name":     "Hiedra " + version,
		"tag_name": tag,
		"body":     notes,
		"draft":    true,
	})
	resp, err := api(token, http.MethodPost, update.API+"/releases", "application/json", body)
	if err != nil {
		undo()
		return fmt.Errorf("creating the release (nothing was published): %w", err)
	}
	var rel struct {
		ID  int64  `json:"id"`
		URL string `json:"html_url"`
	}
	if err := json.Unmarshal(resp, &rel); err != nil || rel.ID == 0 {
		undo()
		return fmt.Errorf("unexpected response from GitHub when creating the release: %s", resp)
	}
	relAPI := fmt.Sprintf("%s/releases/%d", update.API, rel.ID)
	uploads := fmt.Sprintf("https://uploads.github.com/repos/%s/releases/%d/assets", update.Repo, rel.ID)
	for _, f := range files {
		fmt.Println("Uploading", f, "…")
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err == nil {
			_, err = api(token, http.MethodPost, uploads+"?name="+url.QueryEscape(f), "application/octet-stream", b)
		}
		if err != nil {
			api(token, http.MethodDelete, relAPI, "", nil)
			undo()
			return fmt.Errorf("uploading %s (nothing was published): %w", f, err)
		}
	}
	if err := sh("git", "push", "-q", "origin", "main", tag); err != nil {
		return fmt.Errorf("the release is a draft with the files, but the push failed; rerun `git push origin main %s` and publish the draft at %s: %w", tag, rel.URL, err)
	}
	resp, err = api(token, http.MethodPatch, relAPI, "application/json", []byte(`{"draft":false}`))
	if err != nil {
		return fmt.Errorf("tag pushed, but the release is still a draft; publish it at %s: %w", rel.URL, err)
	}
	json.Unmarshal(resp, &rel)
	fmt.Printf("\nPublished: %s\n", rel.URL)
	return nil
}

// build compiles the release binaries into dir and returns the file names
// (SHA256SUMS last). Both builds run from the tagged commit with a clean
// tree, so About shows the release commit without "local changes".
func build(dir, macZip string) ([]string, error) {
	os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	os.RemoveAll("bin")
	steps := []struct {
		args []string
		out  string // in bin
		name string
	}{
		{[]string{"build", "GOOS=linux", "ARCH=amd64"}, "hiedra", update.AssetName("linux", "amd64")},
		{[]string{"build", "GOOS=windows", "ARCH=amd64"}, "hiedra.exe", update.AssetName("windows", "amd64")},
	}
	var names []string
	for _, s := range steps {
		fmt.Println("Building", s.name, "…")
		cmd := exec.Command("wails3", s.args...)
		var log bytes.Buffer
		cmd.Stdout, cmd.Stderr = &log, &log
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("wails3 %s: %w\n%s", strings.Join(s.args, " "), err, log.String())
		}
		if err := copyFile(filepath.Join("bin", s.out), filepath.Join(dir, s.name)); err != nil {
			return nil, err
		}
		names = append(names, s.name)
	}
	if macZip != "" {
		name := update.AssetName("darwin", "")
		if err := copyFile(macZip, filepath.Join(dir, name)); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	// Same format as `sha256sum`, so it can be checked by hand too.
	var sums strings.Builder
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return nil, err
		}
		h := sha256.Sum256(b)
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(h[:]), n)
	}
	if err := os.WriteFile(filepath.Join(dir, update.SumsName), []byte(sums.String()), 0o644); err != nil {
		return nil, err
	}
	return append(names, update.SumsName), nil
}

// releaseNotes reads the given file or lists the commits since the last
// tag (skipping earlier release commits).
func releaseNotes(file string) (string, error) {
	if file != "" {
		b, err := os.ReadFile(file)
		return strings.TrimSpace(string(b)), err
	}
	rng := "HEAD"
	if last := out("git", "describe", "--tags", "--abbrev=0"); last != "" {
		rng = last + "..HEAD"
	}
	var lines []string
	for _, s := range strings.Split(out("git", "log", "--no-merges", "--format=%s", rng), "\n") {
		if s != "" && !strings.HasPrefix(s, "Release v") {
			lines = append(lines, "- "+s)
		}
	}
	if len(lines) == 0 {
		return "", errors.New("no new commits since the last release")
	}
	return strings.Join(lines, "\n"), nil
}

func api(token, method, url, contentType string, body []byte) ([]byte, error) {
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("%s %s: %s %s", method, url, resp.Status, bytes.TrimSpace(b))
	}
	return b, nil
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o755)
}

// dotEnv reads KEY=value lines from path; a missing file gives no values.
// Blank lines and # comments are skipped, and quotes around a value removed.
func dotEnv(path string) map[string]string {
	vars := map[string]string{}
	b, err := os.ReadFile(path)
	if err != nil {
		return vars
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "export "))
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.HasPrefix(line, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		vars[strings.TrimSpace(k)] = v
	}
	return vars
}

func sh(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

// out runs a query and returns its trimmed stdout ("" on error).
func out(name string, args ...string) string {
	b, _ := exec.Command(name, args...).Output()
	return strings.TrimSpace(string(b))
}

func indent(s string) string {
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}
