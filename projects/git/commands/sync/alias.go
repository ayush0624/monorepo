package sync

import (
	"os/exec"

	"github.com/spf13/cobra"
)

// ShellAlias preserves the system sync command outside initialized stacks.
func (c *Command) ShellAlias() *cobra.Command {
	return &cobra.Command{
		Use:                "system-sync",
		Hidden:             true,
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && c.repo.Initialized() {
				return c.Run(cmd.OutOrStdout())
			}
			system := exec.Command("/bin/sync", args...)
			system.Stdout = cmd.OutOrStdout()
			system.Stderr = cmd.ErrOrStderr()
			return system.Run()
		},
	}
}
