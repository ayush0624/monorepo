package loader

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"
)

type LoaderSuite struct {
	suite.Suite
	archive string
	idFile  string
}

func TestLoader(t *testing.T) { suite.Run(t, new(LoaderSuite)) }

func (s *LoaderSuite) SetupTest() {
	dir := s.T().TempDir()
	s.archive = filepath.Join(dir, "image.tar")
	s.idFile = filepath.Join(dir, "image.id")
}

func (s *LoaderSuite) TestReadsImageIDWithoutOpeningArchive() {
	id := "sha256:" + strings.Repeat("a", 64)
	s.Require().NoError(os.WriteFile(s.idFile, []byte(id+"\n"), 0600))
	image, err := New(s.archive, s.idFile)
	s.Require().NoError(err)
	s.Equal(id, image.ImageID())
}

func (s *LoaderSuite) TestMissingImageIDFailsAtConstruction() {
	_, err := New(s.archive, s.idFile)
	s.ErrorIs(err, os.ErrNotExist)
	s.ErrorContains(err, s.idFile)
}
