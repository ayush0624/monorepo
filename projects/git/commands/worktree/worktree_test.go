package worktree

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ayush0624/monorepo/projects/git/commands/branch"
	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/ayush0624/monorepo/projects/git/testing"
	"github.com/stretchr/testify/suite"
)

type WorktreeSuite struct{ repotest.Suite }

func TestWorktree(t *testing.T) {
	suite.Run(t, new(WorktreeSuite))
}

func (s *WorktreeSuite) TestRequiresBranch() {
	cmd := New(s.Repo).Cobra()
	cmd.SetArgs([]string{"directory"})
	s.ErrorContains(cmd.Execute(), "accepts 2 arg(s)")
}

func (s *WorktreeSuite) TestMissingSpiceLeavesWorktreeUntouched() {
	t := s.T()
	t.Setenv("RUNFILES_MANIFEST_FILE", "")
	t.Setenv("RUNFILES_DIR", t.TempDir())
	dir := filepath.Join(t.TempDir(), "new tree")
	s.ErrorIs(New(s.Repo).Run(dir, "base"), os.ErrNotExist)
	s.NoDirExists(dir)
}

func (s *WorktreeSuite) TestCreateStackInWorktree() {
	s.InitSpice()
	dir := filepath.Join(s.T().TempDir(), "second tree")
	s.Require().NoError(New(s.Repo).Run(dir, "base"))

	other := repository.New(dir)
	s.AssertBranch(other, "base")
	s.Require().NoError(branch.New(other).Run("child"))
	s.AssertBranch(other, "child")

	_, err := other.Git("switch", "--detach", "master")
	s.Require().NoError(err)
	s.Require().NoError(branch.New(other).Run("next"))
	s.AssertBranch(other, "next")
	s.AssertBranch(s.Repo, "master")
}
