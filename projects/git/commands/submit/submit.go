// Package submit passes stack submission options through to git-spice.
package submit

import (
	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/spf13/cobra"
)

type Command struct{ repo *repository.Client }

func New(repo *repository.Client) *Command { return &Command{repo: repo} }

func (c *Command) Cobra() *cobra.Command {
	return &cobra.Command{
		Use:                "pr [flags]",
		Short:              "Submit the stack with git-spice",
		DisableFlagParsing: true,
		RunE:               func(_ *cobra.Command, args []string) error { return c.Run(args) },
	}
}

func (c *Command) Run(args []string) error {
	return c.repo.Spice(append([]string{"stack", "submit"}, args...)...)
}
