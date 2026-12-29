package database

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/ayush0624/monorepo/common/go/postgres"
	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type ServerSuite struct {
	suite.Suite
	engine *client.Client
	dev    *Server
}

func TestServer(t *testing.T) { suite.Run(t, new(ServerSuite)) }

func (s *ServerSuite) SetupTest() {
	t := s.T()
	engine, err := client.New(client.FromEnv)
	s.Require().NoError(err)
	t.Cleanup(func() { require.NoError(t, engine.Close()) })
	s.engine = engine
	s.dev, err = New(engine, Config{Worktree: t.TempDir(), Target: "//example:dev", StateDir: t.TempDir()})
	s.Require().NoError(err)
	name := s.dev.data.name
	_, err = engine.VolumeInspect(t.Context(), name, client.VolumeInspectOptions{})
	s.Require().True(errdefs.IsNotFound(err), "expected a fresh test volume name")
	t.Cleanup(func() {
		_, err := engine.VolumeRemove(context.Background(), name, client.VolumeRemoveOptions{})
		if !errdefs.IsNotFound(err) {
			require.NoError(t, err)
		}
	})
}

func (s *ServerSuite) start() *postgres.Instance {
	t := s.T()
	t.Helper()
	server, err := s.dev.Start(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, server.Close()) })
	return server
}

func (s *ServerSuite) seedDatabase() *url.URL {
	t := s.T()
	t.Helper()
	first, err := s.dev.Start(t.Context())
	s.Require().NoError(err)
	defer func() { s.Require().NoError(first.Close()) }()
	endpoint, err := url.Parse(first.URL())
	s.Require().NoError(err)
	conn, err := sql.Open("postgres", first.URL())
	s.Require().NoError(err)
	defer conn.Close()
	_, err = conn.ExecContext(t.Context(), "CREATE TABLE records AS SELECT 42 AS value")
	s.Require().NoError(err)
	return endpoint
}

func (s *ServerSuite) TestCancelledCreationAllowsRetry() {
	ctx, cancel := context.WithCancel(s.T().Context())
	cancel()
	_, err := s.dev.data.create(ctx)
	s.Require().ErrorIs(err, context.Canceled)
	_, err = s.dev.data.open(s.T().Context())
	s.NoError(err)
}

func (s *ServerSuite) TestRestartPreservesRowsAndCredentials() {
	ctx := s.T().Context()
	original := s.seedDatabase()
	second := s.start()

	// Reconnect with the first password on the second server's assigned port.
	endpoint, err := url.Parse(second.URL())
	s.Require().NoError(err)
	endpoint.User = original.User
	after, err := sql.Open("postgres", endpoint.String())
	s.Require().NoError(err)
	defer after.Close()
	var value int
	s.Require().NoError(after.QueryRowContext(ctx, "SELECT value FROM records").Scan(&value))
	s.Equal(42, value)
}

func (s *ServerSuite) TestSecondOwnerCannotTakeOver() {
	first := s.start()
	_, err := s.dev.Start(s.T().Context())
	s.Require().ErrorContains(err, "already in use")
	conn, err := sql.Open("postgres", first.URL())
	s.Require().NoError(err)
	defer conn.Close()
	s.NoError(conn.PingContext(s.T().Context()))
}

func (s *ServerSuite) TestMissingCredentialDoesNotResetVolume() {
	path := s.dev.data.passwordFile
	_, err := s.dev.data.open(s.T().Context())
	s.Require().NoError(err)
	file, err := os.Stat(path)
	s.Require().NoError(err)
	s.Equal(os.FileMode(0600), file.Mode().Perm())
	s.Require().NoError(os.Remove(path))
	_, err = s.dev.Start(s.T().Context())
	s.ErrorContains(err, "restore the credentials")
	_, err = os.Stat(path)
	s.ErrorIs(err, os.ErrNotExist)
}

func (s *ServerSuite) TestRejectsIncompatibleVolume() {
	labels := s.dev.data.labels()
	labels["monorepo.postgres.major"] = "17"
	_, err := s.engine.VolumeCreate(s.T().Context(), client.VolumeCreateOptions{Name: s.dev.data.name, Labels: labels})
	s.Require().NoError(err)
	_, err = s.dev.Start(s.T().Context())
	s.ErrorContains(err, "major version")
}

func TestDatabaseIdentity(t *testing.T) {
	dev := Config{Target: "//app:dev", Worktree: t.TempDir(), StateDir: t.TempDir()}
	name, err := dev.name()
	require.NoError(t, err)
	alias := filepath.Join(t.TempDir(), "alias")
	require.NoError(t, os.Symlink(dev.Worktree, alias))
	dev.Worktree = alias
	same, err := dev.name()
	require.NoError(t, err)
	require.Equal(t, name, same)
	dev.Target = "//another:dev"
	other, err := dev.name()
	require.NoError(t, err)
	require.NotEqual(t, name, other)
	dev.Target = "//app:dev"
	dev.Worktree = t.TempDir()
	other, err = dev.name()
	require.NoError(t, err)
	require.NotEqual(t, name, other)
}
