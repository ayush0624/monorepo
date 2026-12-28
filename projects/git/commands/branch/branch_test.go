package branch

import (
	"testing"

	"github.com/ayush0624/monorepo/projects/git/testing"
	"github.com/stretchr/testify/suite"
)

type BranchSuite struct{ repotest.Suite }

func TestBranch(t *testing.T) {
	suite.Run(t, new(BranchSuite))
}

func (s *BranchSuite) TestBranchFromDetachedMaster() {
	s.InitSpice()
	_, err := s.Repo.Git("switch", "--detach", "master")
	s.Require().NoError(err)
	s.Require().NoError(New(s.Repo).Run("next"))
	s.AssertBranch(s.Repo, "next")
}

func (s *BranchSuite) TestRequiresName() {
	cmd := New(s.Repo).Cobra()
	cmd.SetArgs([]string{})
	s.Error(cmd.Execute())
	s.AssertBranch(s.Repo, "master")
}
