package main

import (
	"context"
	"errors"
	"time"

	"hiedra/internal/git"
	"hiedra/internal/i18n"
)

// remoteTimeout bounds network operations so an unreachable server can't
// leave the UI waiting forever.
const remoteTimeout = 5 * time.Minute

// errNoUpstream tells the UI to offer publishing the branch instead.
var errNoUpstream = errors.New("no-upstream")

func (s *Session) remoteCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(s.ctx, remoteTimeout)
}

// currentBranch returns the checked-out branch, or an error when detached.
func (s *Session) currentBranch() (*git.Branch, error) {
	branches, err := s.repo.Branches(s.ctx)
	if err != nil {
		return nil, err
	}
	for i := range branches {
		if branches[i].Current {
			return &branches[i], nil
		}
	}
	return nil, i18n.Error("HEAD is detached: check out a branch first")
}

// FetchPlan returns the command Fetch would run.
func (s *Session) FetchPlan() string { return git.FetchCmd().String() }

// Fetch downloads new commits from all remotes.
func (s *Session) Fetch() error {
	ctx, cancel := s.remoteCtx()
	defer cancel()
	return s.repo.Run(ctx, git.FetchCmd())
}

func (s *Session) pullCmd() (git.Cmd, error) {
	b, err := s.currentBranch()
	if err != nil {
		return git.Cmd{}, err
	}
	if b.Upstream == "" {
		return git.Cmd{}, errNoUpstream
	}
	return git.PullCmd(s.repo.ConfiguredPullMode(s.ctx)), nil
}

// PullPlan returns the command Pull would run, rebasing or merging as
// pull.rebase says.
func (s *Session) PullPlan() (string, error) {
	c, err := s.pullCmd()
	return c.String(), err
}

// Pull integrates the upstream branch into the current one.
func (s *Session) Pull() error {
	c, err := s.pullCmd()
	if err != nil {
		return err
	}
	ctx, cancel := s.remoteCtx()
	defer cancel()
	return s.repo.Run(ctx, c)
}

func (s *Session) pushCmd() (git.Cmd, error) {
	b, err := s.currentBranch()
	if err != nil {
		return git.Cmd{}, err
	}
	if b.Upstream == "" || b.Gone {
		return git.Cmd{}, errNoUpstream
	}
	return git.PushCmd(b.Remote, b.Name, b.RemoteBranch), nil
}

// PushPlan returns the command Push would run, or "no-upstream".
func (s *Session) PushPlan() (string, error) {
	c, err := s.pushCmd()
	return c.String(), err
}

// Push uploads the current branch to its upstream.
func (s *Session) Push() error {
	c, err := s.pushCmd()
	if err != nil {
		return err
	}
	ctx, cancel := s.remoteCtx()
	defer cancel()
	return s.repo.Run(ctx, c)
}

func (s *Session) publishCmd(remote string) (git.Cmd, error) {
	b, err := s.currentBranch()
	if err != nil {
		return git.Cmd{}, err
	}
	return git.PublishCmd(remote, b.Name), nil
}

// PublishPlan returns the command Publish would run.
func (s *Session) PublishPlan(remote string) (string, error) {
	c, err := s.publishCmd(remote)
	return c.String(), err
}

// Publish pushes the current branch for the first time and tracks it.
func (s *Session) Publish(remote string) error {
	c, err := s.publishCmd(remote)
	if err != nil {
		return err
	}
	ctx, cancel := s.remoteCtx()
	defer cancel()
	return s.repo.Run(ctx, c)
}
