// Package repotest provides isolated Git worktrees for command tests.
package repotest

import (
	"github.com/ayush0624/monorepo/common/go/runfiles"
	"github.com/ayush0624/monorepo/projects/git/repository"
	"github.com/stretchr/testify/suite"
)

// Suite gives each test its own repository, Git configuration, and home.
type Suite struct {
	suite.Suite
	Dir  string
	Repo *repository.Client
}

func (s *Suite) SetupTest() {
	t := s.T()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	s.Dir = t.TempDir()
	s.Repo = s.Client(s.Dir)
	_, err := s.Repo.Git("init", "-b", "master")
	s.Require().NoError(err)
	_, err = s.Repo.Git(
		"-c", "user.name=ayush0624",
		"-c", "user.email=31373700+ayush0624@users.noreply.github.com",
		"commit", "--allow-empty", "-m", "initial",
	)
	s.Require().NoError(err)
}

func (s *Suite) Client(dir string) *repository.Client {
	return repository.New(dir, runfiles.Binary)
}

func (s *Suite) InitSpice() {
	s.T().Helper()
	s.Require().NoError(s.Repo.Spice("repo", "init", "--trunk", "master", "--no-prompt"))
}

func (s *Suite) AssertBranch(repo *repository.Client, expected string) {
	s.T().Helper()
	current, err := repo.Git("branch", "--show-current")
	s.Require().NoError(err)
	s.Equal(expected, current)
}
