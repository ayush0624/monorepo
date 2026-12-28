package stack

import (
	"path/filepath"
	"testing"

	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/ayush0624/monorepo/projects/git/testing"
	"github.com/stretchr/testify/suite"
)

type StackSuite struct{ repotest.Suite }

func TestStack(t *testing.T) {
	suite.Run(t, new(StackSuite))
}

func (s *StackSuite) execute(repo *repository.Client, args ...string) {
	s.T().Helper()
	cmd := New(repo).Cobra()
	cmd.SetArgs(args)
	s.Require().NoError(cmd.Execute())
}

func (s *StackSuite) TestCreateStackInWorktree() {
	s.InitSpice()
	dir := filepath.Join(s.T().TempDir(), "second tree")
	s.execute(s.Repo, "gwt", dir, "base")

	other := s.Client(dir)
	s.AssertBranch(other, "base")
	s.execute(other, "gb", "child")
	s.AssertBranch(other, "child")

	_, err := other.Git("switch", "--detach", "master")
	s.Require().NoError(err)
	s.execute(other, "gb", "next")
	s.AssertBranch(other, "next")
	s.AssertBranch(s.Repo, "master")
}
