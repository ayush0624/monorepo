package sync

import (
	"github.com/ayush0624/monorepo/projects/git/commands/status"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/ayush0624/monorepo/projects/git/testing"
	"github.com/stretchr/testify/suite"
)

type SyncSuite struct{ repotest.Suite }

func TestSync(t *testing.T) {
	suite.Run(t, new(SyncSuite))
}

func (s *SyncSuite) TestRefusesUntrackedChanges() {
	s.Require().NoError(os.WriteFile(filepath.Join(s.Dir, "new"), nil, 0600))
	s.ErrorContains(New(s.Repo, status.New(s.Repo)).Run(io.Discard), "commit or stash")
}
