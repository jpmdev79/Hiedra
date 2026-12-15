package git

import (
	"context"
	"strings"
	"testing"
)

// conflictRepo has main and feature both editing line 2 of f.txt, plus a
// non-conflicting edit on feature at the end of the file.
func conflictRepo(t *testing.T) (*Repo, func(string, string), func(...string) string) {
	r, write, git := newTestRepo(t)
	write("f.txt", "1\n2\n3\n4\n5\n6\n7\n8\n")
	git("add", ".")
	git("commit", "-qm", "base")
	git("checkout", "-qb", "feature")
	write("f.txt", "1\nfeature\n3\n4\n5\n6\n7\n8 feature\n")
	git("commit", "-qam", "feature edit")
	git("checkout", "-q", "main")
	write("f.txt", "1\nmain\n3\n4\n5\n6\n7\n8\n")
	git("commit", "-qam", "main edit")
	return r, write, git
}

func TestMergeConflictResolution(t *testing.T) {
	ctx := context.Background()
	r, _, git := conflictRepo(t)

	if op := r.Operation(ctx); op.Kind != "" {
		t.Fatalf("no operation expected, got %+v", op)
	}
	if err := r.Run(ctx, MergeCmd("feature")); err == nil {
		t.Fatal("merge should stop on conflicts")
	}
	op := r.Operation(ctx)
	if op.Kind != "merge" || op.Ours != "main" || op.Theirs != "feature" {
		t.Fatalf("operation = %+v", op)
	}
	st, _ := r.Status(ctx)
	if paths(st.Conflicted) != "U f.txt" {
		t.Fatalf("conflicted = %+v", st.Conflicted)
	}

	c, err := r.ConflictFor(ctx, "f.txt")
	must(t, err)
	var conflicts []Segment
	var merged strings.Builder
	for _, s := range c.Segments {
		if s.Conflict {
			conflicts = append(conflicts, s)
		} else {
			merged.WriteString(s.Text)
		}
	}
	if len(conflicts) != 1 || conflicts[0].Ours != "main\n" || conflicts[0].Theirs != "feature\n" || conflicts[0].Base != "2\n" {
		t.Fatalf("segments = %+v", c.Segments)
	}
	if !strings.Contains(merged.String(), "8 feature\n") {
		t.Errorf("non-conflicting change should be merged automatically: %q", merged.String())
	}

	// Resolve keeping both sides, then continue.
	var out strings.Builder
	for _, s := range c.Segments {
		if s.Conflict {
			out.WriteString(s.Ours + s.Theirs)
		} else {
			out.WriteString(s.Text)
		}
	}
	must(t, r.SaveResolution("f.txt", out.String()))
	must(t, r.Run(ctx, MarkResolvedCmd("f.txt"), ContinueCmd(op.Kind)))
	if op := r.Operation(ctx); op.Kind != "" {
		t.Fatalf("merge should be finished, got %+v", op)
	}
	if got := git("show", "HEAD:f.txt"); got != "1\nmain\nfeature\n3\n4\n5\n6\n7\n8 feature\n" {
		t.Errorf("merged file = %q", got)
	}
	if !strings.HasPrefix(git("log", "-1", "--format=%s"), "Merge branch 'feature'") {
		t.Errorf("merge commit should keep git's message")
	}
	if body := git("log", "-1", "--format=%b"); strings.Contains(body, "#") {
		t.Errorf("comment lines must be stripped from the merge message: %q", body)
	}
	if err := r.SaveResolution("../escape.txt", "x"); err == nil {
		t.Error("paths outside the repo must be rejected")
	}
}

func TestRebaseConflictAbort(t *testing.T) {
	ctx := context.Background()
	r, _, git := conflictRepo(t)
	git("checkout", "-q", "feature")
	before := git("rev-parse", "HEAD")

	if err := r.Run(ctx, RebaseCmd("main")); err == nil {
		t.Fatal("rebase should stop on conflicts")
	}
	op := r.Operation(ctx)
	if op.Kind != "rebase" || op.Ours != "main" || op.Theirs != "feature" || op.Step != 1 || op.Total != 1 {
		t.Fatalf("operation = %+v", op)
	}
	// Taking "theirs" during a rebase keeps the replayed commit's version.
	must(t, r.Run(ctx, CheckoutSideCmds("theirs", "f.txt")...))
	if got := git("diff", "--cached", "--name-only"); got != "f.txt\n" {
		t.Fatalf("resolved file should be staged: %q", got)
	}
	must(t, r.Run(ctx, AbortCmd("rebase")))
	if r.Operation(ctx).Kind != "" || git("rev-parse", "HEAD") != before {
		t.Fatal("abort should restore the branch")
	}
}

func TestBranchesAndStashes(t *testing.T) {
	ctx := context.Background()
	r, write, git := conflictRepo(t)

	must(t, r.Run(ctx, CreateBranchCmd("topic/x", "HEAD~1", false)))
	must(t, r.Run(ctx, RenameBranchCmd("topic/x", "topic/y")))
	git("config", "branch.main.remote", ".")
	git("config", "branch.main.merge", "refs/heads/topic/y")

	branches, err := r.Branches(ctx)
	must(t, err)
	byName := map[string]Branch{}
	for _, b := range branches {
		byName[b.Name] = b
	}
	if m := byName["main"]; !m.Current || m.Upstream != "topic/y" || m.Ahead != 1 || m.Behind != 0 {
		t.Errorf("main = %+v", m)
	}
	if _, ok := byName["topic/y"]; !ok {
		t.Errorf("renamed branch missing: %+v", branches)
	}
	if err := r.Run(ctx, DeleteBranchCmd("feature", false)); err == nil {
		t.Error("deleting an unmerged branch without force should fail")
	}
	must(t, r.Run(ctx, DeleteBranchCmd("feature", true)))

	write("f.txt", "stashed\n")
	git("stash", "push", "-q", "-m", "wip stuff")
	stashes, err := r.Stashes(ctx)
	must(t, err)
	if len(stashes) != 1 || stashes[0].Ref != "stash@{0}" || !strings.Contains(stashes[0].Message, "wip stuff") {
		t.Errorf("stashes = %+v", stashes)
	}

	must(t, r.Run(ctx, SwitchDetachCmd("HEAD~1")))
	if h, _ := r.Head(ctx); h.Branch != "" {
		t.Errorf("should be detached: %+v", h)
	}
	must(t, r.Run(ctx, SwitchCmd("main")))
}

func TestCmdEnvRendering(t *testing.T) {
	if s := ContinueCmd("rebase").String(); s != "GIT_EDITOR=true git rebase --continue" {
		t.Errorf("got %q", s)
	}
}

// TestModifyDeleteConflict covers a file one side deleted and the other
// modified: taking the deleting side must remove it, not fail because
// that side has no version to check out.
func TestModifyDeleteConflict(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		side    string // the side chosen
		deleted bool   // whether the file must end up deleted
	}{
		{"theirs", true}, // feature deleted it
		{"ours", false},
	} {
		t.Run(tc.side, func(t *testing.T) {
			r, write, git := newTestRepo(t)
			write("f.txt", "base\n")
			write("keep.txt", "k\n")
			git("add", ".")
			git("commit", "-qm", "base")
			git("checkout", "-qb", "feature")
			git("rm", "-q", "f.txt")
			git("commit", "-qm", "drop f")
			git("checkout", "-q", "main")
			write("f.txt", "main\n")
			git("commit", "-qam", "edit f")
			if err := r.Run(ctx, MergeCmd("feature")); err == nil {
				t.Fatal("merge should stop on the modify/delete conflict")
			}
			st, _ := r.Status(ctx)
			if len(st.Conflicted) != 1 || st.Conflicted[0].Conflict != "UD" {
				t.Fatalf("conflicted = %+v", st.Conflicted)
			}
			// The editor shows what deleting would lose: main's edit.
			c, err := r.ConflictFor(ctx, "f.txt")
			must(t, err)
			if !c.HasOurs || c.HasTheirs || !strings.Contains(c.Diff, "-base\n+main\n") {
				t.Fatalf("conflict = %+v", c)
			}

			cmds, err := r.ResolveSideCmds(ctx, tc.side, "f.txt")
			must(t, err)
			must(t, r.Run(ctx, cmds...))
			if st, _ := r.Status(ctx); len(st.Conflicted) != 0 {
				t.Fatalf("still conflicted: %+v", st.Conflicted)
			}
			must(t, r.Run(ctx, ContinueCmd("merge")))
			tree := git("ls-tree", "--name-only", "HEAD")
			if got := strings.Contains(tree, "f.txt"); got == tc.deleted {
				t.Errorf("f.txt in merge result = %v, want %v", got, !tc.deleted)
			}
		})
	}
}
