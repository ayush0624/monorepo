// Package sync cleans merged branches and restacks the active worktree.
package sync

import (
	"errors"
	"fmt"
	"io"

	"github.com/ayush0624/monorepo/projects/git/commands/status"
	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/spf13/cobra"
)

type Command struct {
	repo  *repository.Client
	graph *status.Command
}

func New(repo *repository.Client, graph *status.Command) *Command {
	return &Command{repo: repo, graph: graph}
}

func (c *Command) Cobra() *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Clean up merged branches and restack",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return c.Run(cmd.OutOrStdout())
		},
	}
}

func (c *Command) Run(out io.Writer) error {
	changes, err := c.repo.Git("status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return err
	}
	if changes != "" {
		return errors.New("commit or stash your changes before syncing")
	}
	if err := c.repo.Spice("repo", "sync", "--restack=upstack"); err != nil {
		return err
	}
	if err := c.restack(out); err != nil {
		return err
	}
	return c.graph.Run()
}

func (c *Command) restack(out io.Writer) error {
	branch, err := c.repo.CurrentBranch()
	if err != nil {
		return err
	}
	switch branch {
	case "":
		fmt.Fprintln(out, "Detached worktree. Use gt gb NAME to start a new branch from master.")
		return nil
	case "master":
		return c.repo.Spice("repo", "restack")
	default:
		return c.repo.Spice("stack", "restack")
	}
}
