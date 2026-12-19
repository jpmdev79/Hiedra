package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// Remotes lists configured remote names.
func (r *Repo) Remotes(ctx context.Context) ([]string, error) {
	out, err := r.read(ctx, "remote")
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(out)), nil
}

// LastFetch returns when the last fetch happened (unix seconds), from the
// modification time of FETCH_HEAD, or 0 if never.
func (r *Repo) LastFetch() int64 {
	fi, err := os.Stat(filepath.Join(r.GitDir, "FETCH_HEAD"))
	if err != nil {
		return 0
	}
	return fi.ModTime().Unix()
}

// FetchCmd downloads from every remote and drops remote-tracking branches
// deleted on the server.
func FetchCmd() Cmd { return Cmd{Args: []string{"fetch", "--all", "--prune"}} }

// PullMode chooses how pull integrates the upstream branch.
type PullMode string

const (
	PullFFOnly PullMode = "ff-only"
	PullRebase PullMode = "rebase"
	PullMerge  PullMode = "merge"
)

// ConfiguredPullMode follows pull.rebase as git resolves it (repository
// first, then global and system): rebase when it is true (or merges,
// interactive), merge when it is false or unset.
func (r *Repo) ConfiguredPullMode(ctx context.Context) PullMode {
	out, _ := r.read(ctx, "config", "--default", "false", "--get", "pull.rebase")
	return pullModeFor(string(out))
}

func pullModeFor(value string) PullMode {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "false", "no", "off", "0":
		return PullMerge
	}
	return PullRebase
}

// PullCmd fetches the current branch's upstream and integrates it.
func PullCmd(mode PullMode) Cmd {
	flag := "--ff-only"
	switch mode {
	case PullRebase:
		flag = "--rebase"
	case PullMerge:
		flag = "--no-rebase"
	}
	return Cmd{Args: []string{"pull", flag}, Env: noEditor}
}

// PushCmd uploads local to remote's remoteBranch.
func PushCmd(remote, local, remoteBranch string) Cmd {
	ref := local
	if remoteBranch != "" && remoteBranch != local {
		ref = local + ":" + remoteBranch
	}
	return Cmd{Args: []string{"push", remote, ref}}
}

// PublishCmd pushes a branch for the first time and sets it as upstream.
func PublishCmd(remote, branch string) Cmd {
	return Cmd{Args: []string{"push", "-u", remote, branch}}
}
