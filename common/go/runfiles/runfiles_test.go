package runfiles

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

type RunfilesSuite struct {
	suite.Suite
	program string
	root    string
}

func TestRunfiles(t *testing.T) {
	suite.Run(t, new(RunfilesSuite))
}

func (s *RunfilesSuite) SetupTest() {
	t := s.T()
	t.Setenv("RUNFILES_MANIFEST_FILE", "")
	t.Setenv("RUNFILES_DIR", "")
	dir, err := filepath.EvalSymlinks(t.TempDir())
	s.Require().NoError(err)
	exe := filepath.Join(dir, "libexec", "tool")
	s.root = exe + ".runfiles"
	s.Require().NoError(os.MkdirAll(s.root, 0755))
	s.Require().NoError(os.WriteFile(exe, nil, 0755))
	s.program = filepath.Join(dir, "tool")
	s.Require().NoError(os.Symlink(exe, s.program))
}

func (s *RunfilesSuite) TestFollowsProgramSymlink() {
	data := filepath.Join(s.root, "data")
	s.Require().NoError(os.WriteFile(data, nil, 0600))
	path, err := lookup(s.program, "data")
	s.Require().NoError(err)
	s.Equal(data, path)
}

func (s *RunfilesSuite) TestUsesRepositoryMapping() {
	mapping := filepath.Join(s.root, "_repo_mapping")
	s.Require().NoError(os.WriteFile(mapping, []byte(",dep,dep+\n"), 0600))
	repo := filepath.Join(s.root, "dep+")
	s.Require().NoError(os.Mkdir(repo, 0755))
	data := filepath.Join(repo, "data")
	s.Require().NoError(os.WriteFile(data, nil, 0600))
	path, err := lookup(s.program, "dep/data")
	s.Require().NoError(err)
	s.Equal(data, path)
}

func (s *RunfilesSuite) TestReportsMissingFile() {
	_, err := lookup(s.program, "missing")
	s.ErrorIs(err, os.ErrNotExist)
}

func (s *RunfilesSuite) TestBinaryRunsWithArguments() {
	s.T().Setenv("RUNFILES_DIR", s.root)
	exe, err := os.Executable()
	s.Require().NoError(err)
	s.Require().NoError(os.Symlink(exe, filepath.Join(s.root, "test")))
	cmd, err := Binary("test", "-test.run=^$")
	s.Require().NoError(err)
	s.Require().Equal([]string{filepath.Join(s.root, "test"), "-test.run=^$"}, cmd.Args)
	s.Contains(cmd.Env, "JAVA_RUNFILES="+s.root)
	s.Contains(cmd.Env, "RUNFILES_DIR="+s.root)
	s.NoError(cmd.Run())
}

func (s *RunfilesSuite) TestBinaryRejectsNonExecutable() {
	s.T().Setenv("RUNFILES_DIR", s.root)
	s.Require().NoError(os.WriteFile(filepath.Join(s.root, "data"), nil, 0600))
	cmd, err := Binary("data")
	s.Error(err)
	s.Nil(cmd)
}
