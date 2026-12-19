package main

//go:generate go run ./internal/genbind

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"hiedra/internal/git"
	"hiedra/internal/i18n"
	"hiedra/internal/update"
)

// App is the bridge between the frontend and the open repositories. Each
// repository is a Session (a tab); the methods in app_bind_gen.go forward to
// the session named by their first argument.
type App struct {
	ctx        context.Context
	initial    string // repository given on the command line, if any
	startupErr string // problem found before the window opened

	mu       sync.Mutex
	sessions map[string]*Session // by id (the repository root)
	state    appState

	pendingUpdate *update.Release // found by CheckUpdate, for InstallUpdate
}

// Tab is an open repository.
type Tab struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// Tabs is the tab bar: open repositories in order and the active one.
type Tabs struct {
	List   []Tab  `json:"list"`
	Active string `json:"active"`
}

// Recent is a repository opened before.
type Recent struct {
	Path   string `json:"path"`
	Name   string `json:"name"`
	Opened int64  `json:"opened"` // unix seconds
}

// appState is persisted between runs.
type appState struct {
	Tabs   []string `json:"tabs"` // repository roots, in tab order
	Active string   `json:"active"`
	Recent []Recent `json:"recent"` // most recent first
	// Names the user gave to repositories, by root; kept after closing the tab.
	Names map[string]string `json:"names,omitempty"`
}

const maxRecent = 15

func NewApp(initial, startupErr string) *App {
	return &App{initial: initial, startupErr: startupErr, sessions: map[string]*Session{}}
}

// StartupError returns a problem found while starting (git missing, bad
// path), to show in the window; "" when everything is fine.
func (a *App) StartupError() string { return a.startupErr }

// SetLanguage sets the language of the messages the backend sends to the
// UI (a locale such as "es"; unsupported ones fall back to English).
func (a *App) SetLanguage(lang string) { i18n.Set(lang) }

// ServiceStartup runs when Wails starts, before the window loads.
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.ctx = ctx
	if exe, err := os.Executable(); err == nil {
		if exe, err = filepath.EvalSymlinks(exe); err == nil {
			update.Cleanup(exe) // the old .exe a Windows update renamed away
		}
	}
	a.loadState()
	saved, active := a.state.Tabs, a.state.Active
	a.state.Tabs = nil
	for _, p := range saved {
		if _, err := a.open(p); err != nil {
			log.Printf("not reopening %s: %v", p, err)
		}
	}
	if a.initial != "" {
		if t, err := a.open(a.initial); err == nil {
			active = t.ID
		}
	}
	if _, ok := a.sessions[active]; ok {
		a.state.Active = active
	} else if len(a.state.Tabs) > 0 {
		a.state.Active = a.state.Tabs[0]
	}
	a.saveState()
	return nil
}

// ServiceShutdown runs when the app quits.
func (a *App) ServiceShutdown() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, s := range a.sessions {
		s.close()
	}
	return nil
}

func (a *App) session(id string) (*Session, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s, ok := a.sessions[id]; ok {
		return s, nil
	}
	return nil, i18n.Errorf("repository %s is not open", id)
}

// open starts a session for the repository containing path, or returns the
// existing tab when it's already open.
func (a *App) open(path string) (Tab, error) {
	repo, err := git.Open(a.ctx, path)
	if err != nil {
		return Tab{}, err
	}
	id := repo.Root
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.sessions[id]; !ok {
		a.sessions[id] = newSession(a.ctx, id, repo)
		a.state.Tabs = append(a.state.Tabs, id)
	}
	a.touchRecent(id)
	return a.tabFor(id), nil
}

// tabFor builds the tab of an open repository. Caller holds mu.
func (a *App) tabFor(root string) Tab {
	return Tab{ID: root, Name: a.nameFor(root), Path: root}
}

// nameFor is the name shown for a repository: the one the user gave it, or
// its folder name. Caller holds mu.
func (a *App) nameFor(root string) string {
	if n := a.state.Names[root]; n != "" {
		return n
	}
	return filepath.Base(root)
}

// GetTabs returns the open tabs and the active one.
func (a *App) GetTabs() Tabs {
	a.mu.Lock()
	defer a.mu.Unlock()
	t := Tabs{List: []Tab{}, Active: a.state.Active}
	for _, id := range a.state.Tabs {
		t.List = append(t.List, a.tabFor(id))
	}
	return t
}

// OpenRepo opens path in a new tab (or focuses its tab) and activates it.
func (a *App) OpenRepo(path string) (Tab, error) {
	t, err := a.open(path)
	if err != nil {
		return Tab{}, err
	}
	a.mu.Lock()
	a.state.Active = t.ID
	a.mu.Unlock()
	a.saveState()
	return t, nil
}

// CloseRepo closes a tab.
func (a *App) CloseRepo(id string) {
	a.mu.Lock()
	if s, ok := a.sessions[id]; ok {
		s.close()
		delete(a.sessions, id)
	}
	i := slices.Index(a.state.Tabs, id)
	if i >= 0 {
		a.state.Tabs = slices.Delete(a.state.Tabs, i, i+1)
	}
	if a.state.Active == id {
		a.state.Active = ""
		if len(a.state.Tabs) > 0 {
			a.state.Active = a.state.Tabs[min(max(i, 0), len(a.state.Tabs)-1)]
		}
	}
	a.mu.Unlock()
	a.saveState()
}

// SetActive remembers which tab is in front.
func (a *App) SetActive(id string) {
	a.mu.Lock()
	if _, ok := a.sessions[id]; ok {
		a.state.Active = id
		a.touchRecent(id)
	}
	a.mu.Unlock()
	a.saveState()
}

// MoveTab reorders the tab bar.
func (a *App) MoveTab(id string, to int) {
	a.mu.Lock()
	if i := slices.Index(a.state.Tabs, id); i >= 0 && to >= 0 && to < len(a.state.Tabs) {
		a.state.Tabs = slices.Insert(slices.Delete(a.state.Tabs, i, i+1), to, id)
	}
	a.mu.Unlock()
	a.saveState()
}

// RenameTab gives a repository a custom name; "" goes back to the folder
// name. The name is remembered for the repository, not just this tab.
func (a *App) RenameTab(id, name string) Tab {
	name = strings.TrimSpace(name)
	a.mu.Lock()
	if name == "" || name == filepath.Base(id) {
		delete(a.state.Names, id)
	} else {
		if a.state.Names == nil {
			a.state.Names = map[string]string{}
		}
		a.state.Names[id] = name
	}
	t := a.tabFor(id)
	a.mu.Unlock()
	a.saveState()
	return t
}

// Recents lists previously opened repositories that still exist.
func (a *App) Recents() []Recent {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := []Recent{}
	for _, r := range a.state.Recent {
		if fi, err := os.Stat(r.Path); err == nil && fi.IsDir() {
			r.Name = a.nameFor(r.Path)
			out = append(out, r)
		}
	}
	return out
}

// ForgetRecent removes a repository from the recent list.
func (a *App) ForgetRecent(path string) {
	a.mu.Lock()
	a.state.Recent = slices.DeleteFunc(a.state.Recent, func(r Recent) bool { return r.Path == path })
	a.mu.Unlock()
	a.saveState()
}

// PickFolder shows a native folder chooser; "" when cancelled.
func (a *App) PickFolder() (string, error) {
	home, _ := os.UserHomeDir()
	return application.Get().Dialog.OpenFile().
		SetTitle(i18n.T("Open repository")).
		SetDirectory(home).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
}

// touchRecent moves root to the front of the recent list. Caller holds mu.
func (a *App) touchRecent(root string) {
	a.state.Recent = slices.DeleteFunc(a.state.Recent, func(r Recent) bool { return r.Path == root })
	a.state.Recent = slices.Insert(a.state.Recent, 0, Recent{Path: root, Name: filepath.Base(root), Opened: time.Now().Unix()})
	if len(a.state.Recent) > maxRecent {
		a.state.Recent = a.state.Recent[:maxRecent]
	}
}

func statePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "hiedra", "state.json"), nil
}

func (a *App) loadState() {
	p, err := statePath()
	if err != nil {
		return
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err == nil {
		err = json.Unmarshal(b, &a.state)
	}
	if err != nil {
		log.Printf("ignoring saved state: %v", err)
	}
}

func (a *App) saveState() {
	a.mu.Lock()
	b, err := json.MarshalIndent(a.state, "", "  ")
	a.mu.Unlock()
	p, perr := statePath()
	if err == nil {
		err = perr
	}
	if err == nil {
		err = os.MkdirAll(filepath.Dir(p), 0o755)
	}
	if err == nil {
		err = os.WriteFile(p, b, 0o644)
	}
	if err != nil {
		log.Printf("saving state: %v", err)
	}
}
