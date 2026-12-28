// Package branch creates a branch above the current stack.
package branch

import (
	"errors"
	"strings"

	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/spf13/cobra"
)

type Command struct{ repo *repository.Client }

func New(repo *repository.Client) *Command { return &Command{repo: repo} }

func (c *Command) Cobra() *cobra.Command {
	return &cobra.Command{
		Use:   "gb NAME",
		Short: "Stack a new branch without committing",
		Args:  cobra.ExactArgs(1),
		RunE:  func(_ *cobra.Command, args []string) error { return c.Run(args[0]) },
	}
}

func (c *Command) Run(name string) error {
	branch, err := c.repo.CurrentBranch()
	if err != nil {
		return err
	}
	if branch != "" {
		return c.repo.Spice("branch", "create", "--no-commit", "--", name)
	}

	// Sync can leave this worktree detached if another worktree owns master.
	refs, err := c.repo.Git("rev-parse", "HEAD", "refs/heads/master")
	if err != nil {
		return err
	}
	head, master, _ := strings.Cut(refs, "\n")
	if head != master {
		return errors.New("detached away from master, switch to a tracked branch first")
	}
	return c.repo.Spice("branch", "create", "--no-commit", "--target", "master", "--", name)
}
