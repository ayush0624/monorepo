// Package commit records changes on the current stack.
package commit

import (
	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/spf13/cobra"
)

type Command struct{ repo *repository.Client }

func New(repo *repository.Client) *Command { return &Command{repo: repo} }

func (c *Command) Cobra() *cobra.Command {
	return &cobra.Command{
		Use:   "gc MESSAGE",
		Short: "Commit staged and modified tracked files",
		Args:  cobra.ExactArgs(1),
		RunE:  func(_ *cobra.Command, args []string) error { return c.Run(args[0]) },
	}
}

func (c *Command) Run(message string) error {
	return c.repo.Spice("commit", "create", "--all", "-m", message)
}
