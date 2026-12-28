// Package status displays the branch graph with PR status.
package status

import (
	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/spf13/cobra"
)

type Command struct{ repo *repository.Client }

func New(repo *repository.Client) *Command { return &Command{repo: repo} }

func (c *Command) Cobra() *cobra.Command {
	return &cobra.Command{
		Use:   "st",
		Short: "Show all tracked branches and PR statuses",
		Args:  cobra.NoArgs,
		RunE:  func(_ *cobra.Command, _ []string) error { return c.Run() },
	}
}

func (c *Command) Run() error { return c.repo.Spice("log", "short", "--all", "--cr-status") }
