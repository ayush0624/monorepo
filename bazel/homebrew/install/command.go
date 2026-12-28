// Package install publishes Bazel outputs and optionally installs them with Homebrew.
package install

import (
	"context"
	"fmt"
	"io"

	"github.com/ayush0624/monorepo/bazel/homebrew/publisher"
	"github.com/ayush0624/monorepo/bazel/homebrew/tap"
	"github.com/spf13/cobra"
)

type Command struct {
	tap *tap.Local
}

func New(local *tap.Local) *Command {
	return &Command{tap: local}
}

func (c *Command) Cobra() *cobra.Command {
	var publishOnly bool
	cmd := &cobra.Command{
		Use:          "brew-install FORMULA NAME=PATH...",
		Short:        "Publish a Bazel binary and its runfiles to a local Homebrew tap",
		Args:         cobra.MinimumNArgs(2),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return c.Run(cmd.Context(), args[0], args[1:], publishOnly, cmd.OutOrStdout())
		},
	}
	cmd.Flags().BoolVar(&publishOnly, "publish-only", false, "Publish without installing")
	return cmd
}

func (c *Command) Run(ctx context.Context, name string, files []string, publishOnly bool, out io.Writer) error {
	dir, err := c.tap.Initialize(ctx)
	if err != nil {
		return err
	}
	if err := publisher.New(dir).Publish(name, files); err != nil {
		return fmt.Errorf("publish %s: %w", name, err)
	}
	if publishOnly {
		_, err := fmt.Fprintln(out, "Published", c.tap.Reference(name))
		return err
	}
	return c.tap.Install(ctx, name, out)
}
