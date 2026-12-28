// Package worktree creates tracked worktrees from master.
package worktree

import (
	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/spf13/cobra"
)

type Command struct{ repo *repository.Client }

func New(repo *repository.Client) *Command { return &Command{repo: repo} }

func (c *Command) Cobra() *cobra.Command {
	return &cobra.Command{
		Use:   "gwt DIRECTORY BRANCH",
		Short: "Create a tracked worktree from master",
		Args:  cobra.ExactArgs(2),
		RunE:  func(_ *cobra.Command, args []string) error { return c.Run(args[0], args[1]) },
	}
}

func (c *Command) Run(dir, branch string) error { return c.repo.AddWorktree(dir, branch, "master") }
