package main

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"hiedra/internal/i18n"
	"hiedra/internal/update"
)

// On macOS Hiedra is an .app bundle, so there is no executable to drop into
// the PATH as on Linux. The usual answer (VS Code's "Install 'code' command
// in PATH", Sublime's subl) is a link in /usr/local/bin to the executable
// inside the bundle. Updates replace the bundle at the same path, so the
// link keeps working.
const cliLink = "/usr/local/bin/hiedra"

// CLIStatus says whether the terminal command can be installed and is.
type CLIStatus struct {
	Supported bool   `json:"supported"` // macOS, running from an .app
	Installed bool   `json:"installed"` // cliLink leads to this app
	Link      string `json:"link"`
}

// cliTarget is the executable inside the running .app.
func cliTarget() (string, error) {
	if runtime.GOOS != "darwin" {
		return "", i18n.Error("the terminal command is only installed this way on macOS")
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return "", err
	}
	if _, err := update.Target(exe, runtime.GOOS); err != nil {
		return "", err
	}
	return exe, nil
}

func (a *App) CLIStatus() CLIStatus {
	st := CLIStatus{Link: cliLink}
	exe, err := cliTarget()
	if err != nil {
		return st
	}
	st.Supported = true
	got, err := filepath.EvalSymlinks(cliLink)
	st.Installed = err == nil && got == exe
	return st
}

// InstallCLI points cliLink at this app, asking for an administrator
// password when /usr/local/bin isn't writable (or doesn't exist yet, as on
// a fresh Apple Silicon Mac). Only a link is ever replaced, never a file
// someone put there.
func (a *App) InstallCLI() error {
	exe, err := cliTarget()
	if err != nil {
		return err
	}
	if fi, err := os.Lstat(cliLink); err == nil && fi.Mode()&fs.ModeSymlink == 0 {
		return i18n.Errorf("%s already exists and is not a link; remove it first", cliLink)
	}
	tmp := cliLink + ".new"
	os.Remove(tmp)
	if err := os.Symlink(exe, tmp); err == nil {
		if err := os.Rename(tmp, cliLink); err != nil {
			os.Remove(tmp)
			return err
		}
		return nil
	} else if !errors.Is(err, fs.ErrPermission) && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	script := `do shell script "mkdir -p " & quoted form of "` + filepath.Dir(cliLink) + `" & " && ln -sfn " & quoted form of "` +
		appleScriptString(exe) + `" & " " & quoted form of "` + cliLink + `" with prompt "` +
		appleScriptString(i18n.T("Hiedra wants to install the 'hiedra' terminal command.")) + `" with administrator privileges`
	out, err := exec.Command("osascript", "-e", script).CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "(-128)") { // the user cancelled the password prompt
			return nil
		}
		return i18n.Errorf("could not install the terminal command: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// appleScriptString escapes s for use inside an AppleScript string literal.
func appleScriptString(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}
