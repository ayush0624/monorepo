package worktree

import (
	"os"
	"path/filepath"
	"testing"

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
