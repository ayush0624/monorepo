package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/ayush0624/monorepo/projects/git/commands/branch"
	"github.com/ayush0624/monorepo/projects/git/commands/commit"
	"github.com/ayush0624/monorepo/projects/git/commands/status"
	"github.com/ayush0624/monorepo/projects/git/commands/submit"
	"github.com/ayush0624/monorepo/projects/git/commands/sync"
	"github.com/ayush0624/monorepo/projects/git/commands/worktree"
	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/spf13/cobra"
)

func main() {
	repo := repository.New(os.Getenv("BUILD_WORKING_DIRECTORY"))
	root := &cobra.Command{
		Use:           "gt",
		Short:         "Manage stacked PRs and worktrees with git-spice",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	graph := status.New(repo)
	synchronize := sync.New(repo, graph)
	root.AddCommand(
		graph.Cobra(),
		branch.New(repo).Cobra(),
		commit.New(repo).Cobra(),
		submit.New(repo).Cobra(),
		worktree.New(repo).Cobra(),
		synchronize.Cobra(),
		synchronize.ShellAlias(),
	)
	if err := root.Execute(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			os.Exit(exit.ExitCode())
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
