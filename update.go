package main

import (
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"hiedra/internal/i18n"
	"hiedra/internal/update"
)

// UpdateInfo is the result of looking for a newer release.
type UpdateInfo struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	Notes     string `json:"notes"` // Markdown, from the release
	URL       string `json:"url"`   // release page, for a manual download
	Asset     string `json:"asset"` // what will be downloaded
	Target    string `json:"target"`
	// CanInstall is false when this platform has no binary in the release,
	// the installation isn't writable or this is a development build;
	// Reason then says why, and the UI offers the release page instead.
	CanInstall bool   `json:"canInstall"`
	Reason     string `json:"reason"`
}

// updateAPIEnv points the update check at another server, to try an
// update end to end without publishing; it also allows updating a
// development build.
const updateAPIEnv = "HIEDRA_UPDATE_API"

// CheckUpdate asks GitHub for the newest release.
func (a *App) CheckUpdate() (*UpdateInfo, error) {
	api := update.LatestAPI
	if v := os.Getenv(updateAPIEnv); v != "" {
		api = v
	}
	rel, err := update.Latest(a.ctx, api)
	if err != nil {
		return nil, i18n.Errorf("could not check for the latest version: %w", err)
	}
	info := &UpdateInfo{
		Current:   a.About().Version,
		Latest:    rel.Version,
		Available: update.Newer(rel.Version, a.About().Version),
		Notes:     rel.Notes,
		URL:       rel.URL,
	}
	if !info.Available {
		return info, nil
	}
	info.Reason = func() string {
		if application.Get().Env.Info().Debug && os.Getenv(updateAPIEnv) == "" {
			return i18n.T("This is a development build (wails3 dev).")
		}
		name := update.AssetName(runtime.GOOS, runtime.GOARCH)
		if info.Asset = rel.Assets[name]; name == "" || info.Asset == "" {
			return i18n.Sprintf("Version %s has no download for %s/%s yet.", rel.Version, runtime.GOOS, runtime.GOARCH)
		}
		if rel.Assets[update.SumsName] == "" {
			return i18n.Sprintf("The release has no %s to verify the download.", update.SumsName)
		}
		exe, err := os.Executable()
		if err == nil {
			info.Target, err = update.Target(exe, runtime.GOOS)
		}
		if err == nil {
			err = update.Writable(info.Target)
		}
		if err != nil {
			return i18n.Sprintf("Cannot replace the current installation: %v", err)
		}
		return ""
	}()
	info.CanInstall = info.Reason == ""

	a.mu.Lock()
	a.pendingUpdate = rel
	a.mu.Unlock()
	return info, nil
}

// InstallUpdate downloads the release found by CheckUpdate, verifies it,
// replaces this installation and restarts Hiedra; it only returns on
// failure.
func (a *App) InstallUpdate() error {
	a.mu.Lock()
	rel := a.pendingUpdate
	a.mu.Unlock()
	if rel == nil {
		return i18n.Error("there is no pending update")
	}
	name := update.AssetName(runtime.GOOS, runtime.GOARCH)
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	target, err := update.Target(exe, runtime.GOOS)
	if err != nil {
		return err
	}
	data, err := update.Download(a.ctx, rel.Assets[name])
	if err != nil {
		return i18n.Errorf("download failed: %w", err)
	}
	sums, err := update.Download(a.ctx, rel.Assets[update.SumsName])
	if err != nil {
		return i18n.Errorf("download of %s failed: %w", update.SumsName, err)
	}
	if err := update.Verify(data, name, sums); err != nil {
		return err
	}
	if err := update.Install(runtime.GOOS, target, data); err != nil {
		return i18n.Errorf("could not install: %w", err)
	}
	return a.restart(target)
}

// restart starts the freshly installed Hiedra and closes this one. The
// new process starts in the home folder with no arguments, so it reopens
// the saved tabs rather than whatever repository the old one was started
// in; on Linux it detaches from any terminal on its own.
func (a *App) restart(target string) error {
	a.saveState()
	cmd := exec.Command(target)
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", "-n", target)
	}
	if home, err := os.UserHomeDir(); err == nil {
		cmd.Dir = home
	}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, detachedEnv+"=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	if err := cmd.Start(); err != nil {
		return i18n.Errorf("Hiedra was updated but could not restart (open it again): %w", err)
	}
	cmd.Process.Release()
	application.Get().Quit()
	return nil
}
