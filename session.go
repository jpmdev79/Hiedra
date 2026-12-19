package main

import (
	"context"
	"log"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"hiedra/internal/git"
	"hiedra/internal/graph"
	"hiedra/internal/watch"
)

// Session is one open repository (a tab): its git access, watchers and
// command log. Events it emits carry its id so the frontend can tell tabs
// apart.
type Session struct {
	id   string
	ctx  context.Context // the app's context
	repo *git.Repo
	log  commandLog

	mu          sync.Mutex
	closed      bool
	watcher     *watch.Watcher // .git: refs, HEAD, index
	treeWatcher *watch.Watcher // working tree files
}

// History is everything the graph view needs.
type History struct {
	Name     string        `json:"name"`
	Root     string        `json:"root"`
	Commits  []git.Commit  `json:"commits"`
	Rows     []graph.Row   `json:"rows"`
	Refs     []git.Ref     `json:"refs"`
	Head     git.Head      `json:"head"`
	Branches []git.Branch  `json:"branches"`
	Stashes  []git.Stash   `json:"stashes"`
	Op       git.Operation `json:"op"` // merge/rebase in progress, if any
	Remotes  []string      `json:"remotes"`
	// LastFetch is when the remotes were last fetched (unix seconds, 0 = never).
	LastFetch int64 `json:"lastFetch"`
}

func newSession(ctx context.Context, id string, repo *git.Repo) *Session {
	s := &Session{id: id, ctx: ctx, repo: repo}
	repo.Observe(func(ev git.Event) {
		s.log.record(ev)
		emit("git:command", id, ev)
	})
	w, err := watch.Start(repo.GitDir, func() { s.emit("repo:changed") })
	if err != nil {
		log.Printf("%s: auto-refresh disabled: %v", repo.Root, err)
	}
	s.watcher = w
	go s.watchWorktree() // walking a large tree shouldn't delay the window
	return s
}

func (s *Session) emit(event string) {
	emit(event, s.id)
}

// emit sends an event to the frontend; with several values its data is
// the list of them.
func emit(event string, data ...any) {
	if app := application.Get(); app != nil {
		app.Event.Emit(event, data...)
	}
}

// close stops the watchers; the session must not be used afterwards.
func (s *Session) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	for _, w := range []*watch.Watcher{s.watcher, s.treeWatcher} {
		if w != nil {
			w.Close()
		}
	}
}

// LoadHistory reads the commit graph; hideRemotes leaves out commits only
// reachable from remote-tracking branches.
func (s *Session) LoadHistory(hideRemotes bool) (*History, error) {
	commits, err := s.repo.Log(s.ctx, hideRemotes)
	if err != nil {
		return nil, err
	}
	refs, err := s.repo.Refs(s.ctx)
	if err != nil {
		return nil, err
	}
	head, err := s.repo.Head(s.ctx)
	if err != nil {
		return nil, err
	}
	branches, err := s.repo.Branches(s.ctx)
	if err != nil {
		return nil, err
	}
	stashes, err := s.repo.Stashes(s.ctx)
	if err != nil {
		return nil, err
	}
	remotes, err := s.repo.Remotes(s.ctx)
	if err != nil {
		return nil, err
	}
	return &History{
		Name:      filepath.Base(s.repo.Root),
		Root:      s.repo.Root,
		Commits:   commits,
		Rows:      graph.Layout(commits),
		Refs:      refs,
		Head:      head,
		Branches:  branches,
		Stashes:   stashes,
		Op:        s.repo.Operation(s.ctx),
		Remotes:   remotes,
		LastFetch: s.repo.LastFetch(),
	}, nil
}

// CommitDetail returns metadata and changed files of one commit. For a
// stash it also lists the untracked files it saved.
func (s *Session) CommitDetail(hash string) (*git.CommitDetail, error) {
	d, err := s.repo.Show(s.ctx, hash)
	if err != nil || !s.isStash(hash) {
		return d, err
	}
	untracked, err := s.repo.StashUntracked(s.ctx, hash)
	d.Files = append(d.Files, untracked...)
	return d, err
}

// FileDiff returns the unified diff of one file in a commit (or stash).
func (s *Session) FileDiff(hash, path, oldPath string) (string, error) {
	diff, err := s.repo.Diff(s.ctx, hash, path, oldPath)
	if err == nil && diff == "" && s.isStash(hash) {
		return s.repo.StashUntrackedDiff(s.ctx, hash, path)
	}
	return diff, err
}

// CommandLog returns the git commands run so far, oldest first.
func (s *Session) CommandLog() []git.Event {
	return s.log.snapshot()
}
