package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRemoteRoundTrip(t *testing.T) {
	ctx := context.Background()
	base := t.TempDir()
	gitIn := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=A", "GIT_AUTHOR_EMAIL=a@x",
			"GIT_COMMITTER_NAME=A", "GIT_COMMITTER_EMAIL=a@x")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	origin := filepath.Join(base, "origin.git")
	gitIn(base, "init", "-q", "--bare", "-b", "main", origin)

	// Two clones: "me" (through Repo) and "other" (a teammate).
	me, other := filepath.Join(base, "me"), filepath.Join(base, "other")
	gitIn(base, "clone", "-q", origin, me)
	gitIn(base, "clone", "-q", origin, other)
	for _, d := range []string{me, other} {
		gitIn(d, "config", "user.name", "A")
		gitIn(d, "config", "user.email", "a@x")
	}
	r, err := Open(ctx, me)
	must(t, err)

	remotes, _ := r.Remotes(ctx)
	if len(remotes) != 1 || remotes[0] != "origin" {
		t.Fatalf("remotes = %v", remotes)
	}

	// Publish main for the first time.
	os.WriteFile(filepath.Join(me, "a.txt"), []byte("a\n"), 0o644)
	must(t, r.Run(ctx, StageAllCmd(), CommitCmd("first", "", false)))
	must(t, r.Run(ctx, PublishCmd("origin", "main")))
	branches, _ := r.Branches(ctx)
	if b := branches[0]; b.Upstream != "origin/main" || b.Remote != "origin" || b.RemoteBranch != "main" {
		t.Fatalf("after publish: %+v", b)
	}

	// Teammate pushes; we fetch and see we're behind, then fast-forward.
	gitIn(other, "pull", "-q")
	os.WriteFile(filepath.Join(other, "b.txt"), []byte("b\n"), 0o644)
	gitIn(other, "add", ".")
	gitIn(other, "commit", "-qm", "theirs")
	gitIn(other, "push", "-q")

	must(t, r.Run(ctx, FetchCmd()))
	if r.LastFetch() == 0 {
		t.Error("FETCH_HEAD should exist after fetch")
	}
	branches, _ = r.Branches(ctx)
	if branches[0].Behind != 1 || branches[0].Ahead != 0 {
		t.Fatalf("expected behind 1: %+v", branches[0])
	}
	must(t, r.Run(ctx, PullCmd(PullFFOnly)))

	// Diverge: ff-only refuses, rebase works, then push.
	os.WriteFile(filepath.Join(other, "c.txt"), []byte("c\n"), 0o644)
	gitIn(other, "add", ".")
	gitIn(other, "commit", "-qm", "theirs 2")
	gitIn(other, "push", "-q")
	os.WriteFile(filepath.Join(me, "d.txt"), []byte("d\n"), 0o644)
	must(t, r.Run(ctx, StageAllCmd(), CommitCmd("mine", "", false)))

	err = r.Run(ctx, PullCmd(PullFFOnly))
	if err == nil || !strings.Contains(err.Error(), "fast-forward") {
		t.Fatalf("ff-only pull on diverged branch should fail, got %v", err)
	}
	must(t, r.Run(ctx, PullCmd(PullRebase)))
	must(t, r.Run(ctx, PushCmd("origin", "main", "main")))
	if got := gitIn(origin, "log", "-1", "--format=%s", "main"); got != "mine" {
		t.Errorf("origin main tip = %q", got)
	}
}

func TestPushCmdRendering(t *testing.T) {
	if s := PushCmd("origin", "dev", "develop").String(); s != "git push origin dev:develop" {
		t.Errorf("got %q", s)
	}
	if s := PushCmd("origin", "main", "main").String(); s != "git push origin main" {
		t.Errorf("got %q", s)
	}
}

func TestLogHideRemotes(t *testing.T) {
	ctx := context.Background()
	r, write, git := newTestRepo(t)
	write("a.txt", "a\n")
	must(t, r.Run(ctx, StageAllCmd(), CommitCmd("local", "", false)))
	// A commit that only a remote-tracking ref points at.
	git("checkout", "-qb", "tmp")
	write("b.txt", "b\n")
	must(t, r.Run(ctx, StageAllCmd(), CommitCmd("remote only", "", false)))
	git("update-ref", "refs/remotes/origin/feature", "HEAD")
	git("checkout", "-q", "main")
	git("branch", "-qD", "tmp")

	all, _ := r.Log(ctx, false)
	local, _ := r.Log(ctx, true)
	if len(all) != 2 || len(local) != 1 || local[0].Subject != "local" {
		t.Fatalf("all=%d local=%+v", len(all), local)
	}
}

func TestPullModeFor(t *testing.T) {
	for v, want := range map[string]PullMode{
		"":         PullMerge,
		"false\n":  PullMerge,
		"no":       PullMerge,
		"true\n":   PullRebase,
		"merges\n": PullRebase,
	} {
		if got := pullModeFor(v); got != want {
			t.Errorf("pullModeFor(%q) = %q, want %q", v, got, want)
		}
	}
}
