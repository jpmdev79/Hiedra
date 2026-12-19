package main

import (
	_ "embed"
	"runtime"
	"runtime/debug"

	"hiedra/internal/update"
)

// build/config.yml is the single source of the version (info.version); the
// release script copies it into the Windows .exe metadata and the macOS
// Info.plist.
//
//go:embed build/config.yml
var buildConfig []byte

const repoURL = "https://github.com/" + update.Repo

// About describes this build for the "About" dialog.
type About struct {
	Version  string `json:"version"`
	Commit   string `json:"commit"` // short hash, "" when built outside git
	Dirty    bool   `json:"dirty"`  // built with uncommitted changes
	Date     string `json:"date"`   // commit time, RFC 3339
	Platform string `json:"platform"`
	Repo     string `json:"repo"`
}

func (a *App) About() About {
	ab := About{
		Version:  update.ConfigVersion(buildConfig),
		Platform: runtime.GOOS + "/" + runtime.GOARCH,
		Repo:     repoURL,
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				ab.Commit = s.Value[:min(7, len(s.Value))]
			case "vcs.time":
				ab.Date = s.Value
			case "vcs.modified":
				ab.Dirty = s.Value == "true"
			}
		}
	}
	return ab
}
