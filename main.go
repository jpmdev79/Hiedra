package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"

	"hiedra/internal/git"
	"hiedra/internal/i18n"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

// detachedEnv marks the background child so it doesn't detach again
// (detach_unix.go); a restart after an update clears it.
const detachedEnv = "HIEDRA_DETACHED"

func main() {
	foreground := flag.Bool("f", false, "stay attached to the terminal (show logs)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: hiedra [-f] [path-to-repo]")
		flag.PrintDefaults()
	}
	flag.Parse()
	// An explicit path must be a repository; without one, the current
	// directory is opened if it is one, otherwise the saved tabs or the
	// recent list are shown.
	initial, startupErr := "", ""
	if _, err := exec.LookPath("git"); err != nil {
		startupErr = i18n.T("Git was not found. Install it (on Windows, Git for Windows: https://git-scm.com/download/win) and reopen Hiedra.")
	} else if flag.NArg() > 0 {
		repo, err := git.Open(context.Background(), flag.Arg(0))
		if err != nil {
			// On Windows a GUI binary has no console to print to, so the
			// error is also shown in the window.
			fmt.Fprintln(os.Stderr, "hiedra:", err)
			if runtime.GOOS != "windows" {
				os.Exit(1)
			}
			startupErr = err.Error()
		} else {
			initial = repo.Root
		}
	} else if repo, err := git.Open(context.Background(), "."); err == nil {
		initial = repo.Root
	}
	if !*foreground {
		var args []string
		if initial != "" {
			args = []string{initial}
		}
		detached, err := detach(args)
		if err != nil {
			fmt.Fprintln(os.Stderr, "hiedra: cannot run in background, staying attached:", err)
		} else if detached {
			return
		}
	}
	app := NewApp(initial, startupErr)

	wapp := application.New(application.Options{
		Name:        "Hiedra",
		Description: "Visual git client",
		Services:    []application.Service{application.NewService(app)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Linux: application.LinuxOptions{
			// app_id under Wayland: lets the desktop (and WSLg) match
			// hiedra.desktop for the taskbar icon, which Wayland takes from
			// there rather than from the window.
			ProgramName: "hiedra",
		},
	})

	// macOS only wires Cmd+C/V/X/A/Z and Cmd+Q through the app and Edit
	// menus; elsewhere a menu would add a menu bar.
	if runtime.GOOS == "darwin" {
		menu := application.NewMenu()
		menu.AddRole(application.AppMenu)
		menu.AddRole(application.EditMenu)
		wapp.Menu.SetApplicationMenu(menu)
	}

	wapp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Hiedra",
		Width:            1400,
		Height:           900,
		MinWidth:         800,
		MinHeight:        500,
		BackgroundColour: application.NewRGB(30, 33, 41),
		URL:              "/",
		Linux: application.LinuxWindow{
			Icon: icon,
			// What Wails 2 used by default; keep it.
			WebviewGpuPolicy: application.WebviewGpuPolicyNever,
		},
	})

	if err := wapp.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "hiedra:", err)
		os.Exit(1)
	}
}
