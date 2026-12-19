package main

import (
	"net/url"
	"os"
	"os/exec"
	"runtime"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// OpenURL opens an http(s) link in the default browser. Under WSL there is
// usually no xdg-open (what Wails uses on Linux), so the link goes to the
// Windows browser instead.
func (a *App) OpenURL(link string) {
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return
	}
	if runtime.GOOS == "linux" && os.Getenv("WSL_DISTRO_NAME") != "" {
		for _, c := range [][]string{
			{"wslview", link},
			{"explorer.exe", link},
			{"/mnt/c/Windows/explorer.exe", link},
		} {
			if path, err := exec.LookPath(c[0]); err == nil {
				// explorer.exe exits with 1 even when it worked, so only a
				// failure to start counts.
				cmd := exec.Command(path, c[1:]...)
				if cmd.Start() == nil {
					go cmd.Wait()
					return
				}
			}
		}
	}
	wruntime.BrowserOpenURL(a.ctx, link)
}
