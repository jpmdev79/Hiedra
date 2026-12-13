package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"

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

	// macOS only wires Cmd+C/V/X/A/Z and Cmd+Q through the app and Edit
	// menus; elsewhere a menu would add a menu bar.
	var appMenu *menu.Menu
	if runtime.GOOS == "darwin" {
		appMenu = menu.NewMenuFromItems(menu.AppMenu(), menu.EditMenu())
	}

	// On Linux, Wails turns a zero max size into the size of the monitor the
	// window was created on, so maximising on a larger monitor (e.g. under
	// WSLg) leaves it pinned to the top-left corner at the smaller size.
	var maxWidth, maxHeight int
	if runtime.GOOS == "linux" {
		maxWidth, maxHeight = 16384, 16384
	}

	err := wails.Run(&options.App{
		Title:            "Hiedra",
		Width:            1400,
		Height:           900,
		MinWidth:         800,
		MinHeight:        500,
		MaxWidth:         maxWidth,
		MaxHeight:        maxHeight,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 30, G: 33, B: 41, A: 255},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
		Menu:             appMenu,
		Linux: &linux.Options{
			Icon: icon,
			// app_id under Wayland: lets the desktop (and WSLg) match
			// hiedra.desktop for the taskbar icon, which Wayland takes from
			// there rather than from the window.
			ProgramName: "hiedra",
			// What Wails uses when Linux options are nil; keep it.
			WebviewGpuPolicy: linux.WebviewGpuPolicyNever,
		},
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "hiedra:", err)
		os.Exit(1)
	}
}
