//go:build (linux || darwin) && production

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// detach re-runs hiedra in its own session, detached from the terminal, so
// the shell prompt returns immediately (like `code .`). It reports whether the
// caller should exit. Output of the child goes to a log file, since WebKit is
// chatty on stderr and real errors are still worth keeping.
func detach(args []string) (bool, error) {
	if os.Getenv(detachedEnv) != "" {
		return false, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return false, err
	}
	logFile, err := openLog()
	if err != nil {
		return false, err
	}
	defer logFile.Close()

	cmd := exec.Command(exe, args...)
	cmd.Env = append(os.Environ(), detachedEnv+"=1")
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return false, err
	}
	return true, cmd.Process.Release()
}

// openLog truncates and opens ~/.cache/hiedra/hiedra.log.
func openLog() (*os.File, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir = filepath.Join(dir, "hiedra")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return os.Create(filepath.Join(dir, "hiedra.log"))
}
