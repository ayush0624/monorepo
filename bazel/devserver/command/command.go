// Package command runs the migrator and apps against the same development database.
package command

import (
	"os"
	"syscall"

	"github.com/ayush0624/monorepo/bazel/devserver/database"
	"github.com/ayush0624/monorepo/common/go/postgres"
	"github.com/ayush0624/monorepo/common/go/runfiles"
	"github.com/moby/moby/client"
	"github.com/spf13/cobra"
)

type Command struct {
	worktree string
}

func New(worktree string) *Command {
	return &Command{worktree: worktree}
}

func (c *Command) Cobra() *cobra.Command {
	return &cobra.Command{
		Use:          "devserver TARGET PROGRAM",
		Args:         cobra.ExactArgs(2),
		SilenceUsage: true,
		RunE:         c.run,
	}
}

func (c *Command) run(cmd *cobra.Command, args []string) error {
	program, err := runfiles.Binary(args[1])
	if err != nil {
		return err
	}
	engine, err := client.New(client.FromEnv)
	if err != nil {
		return err
	}
	defer engine.Close()
	runtime, err := postgres.NewLocalRuntime(engine)
	if err != nil {
		return err
	}
	instance, err := runtime.Shared(cmd.Context())
	if err != nil {
		return err
	}
	url, err := database.Open(cmd.Context(), instance, c.worktree, args[0])
	if err != nil {
		return err
	}
	// Environ keeps the managed URL over any inherited value.
	program.Env = append(os.Environ(), "DATABASE_URL="+url)
	return syscall.Exec(program.Path, program.Args, program.Environ())
}
