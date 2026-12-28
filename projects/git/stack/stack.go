// Package stack assembles the gt command tree.
package stack

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/ayush0624/monorepo/common/go/runfiles"
	"github.com/ayush0624/monorepo/projects/git/commands/branch"
	"github.com/ayush0624/monorepo/projects/git/commands/commit"
	"github.com/ayush0624/monorepo/projects/git/commands/status"
	"github.com/ayush0624/monorepo/projects/git/commands/submit"
	"github.com/ayush0624/monorepo/projects/git/commands/sync"
	"github.com/ayush0624/monorepo/projects/git/commands/worktree"
	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/spf13/cobra"
)

type Root struct {
	repo *repository.Client
}

func New(repo *repository.Client) *Root {
	return &Root{repo: repo}
}

func (r *Root) Cobra() *cobra.Command {
	root := &cobra.Command{
		Use:           "gt",
		Short:         "Manage stacked PRs and worktrees with git-spice",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	graph := status.New(r.repo)
	synchronize := sync.New(r.repo, graph)
	root.AddCommand(
		graph.Cobra(),
		branch.New(r.repo).Cobra(),
		commit.New(r.repo).Cobra(),
		submit.New(r.repo).Cobra(),
		worktree.New(r.repo).Cobra(),
		synchronize.Cobra(),
		synchronize.ShellAlias(),
	)
	return root
}

func Run() int {
	repo := repository.New(os.Getenv("BUILD_WORKING_DIRECTORY"), runfiles.Binary)
	err := New(repo).Cobra().Execute()
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	fmt.Fprintln(os.Stderr, err)
	return 1
}
