package database

import (
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/ayush0624/monorepo/common/go/postgres"
	"github.com/lib/pq"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type ServerSuite struct {
	suite.Suite
	instance *postgres.Instance
	admin    *sql.DB
}

func TestServer(t *testing.T) { suite.Run(t, new(ServerSuite)) }

func (s *ServerSuite) SetupTest() {
	t := s.T()
	engine, err := client.New(client.FromEnv)
	s.Require().NoError(err)
	t.Cleanup(func() { require.NoError(t, engine.Close()) })
	runtime, err := postgres.NewLocalRuntime(engine)
	s.Require().NoError(err)
	s.instance, err = runtime.Shared(t.Context())
	s.Require().NoError(err)
	s.admin = s.connect(s.instance.URL())
}

func (s *ServerSuite) connect(endpoint string) *sql.DB {
	t := s.T()
	t.Helper()
	conn, err := sql.Open("postgres", endpoint)
	s.Require().NoError(err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	return conn
}

func (s *ServerSuite) prepare(worktree, target string) {
	t := s.T()
	t.Helper()
	admin := s.admin
	dbName, err := name(worktree, target)
	s.Require().NoError(err)
	var exists bool
	s.Require().NoError(admin.QueryRowContext(t.Context(), "SELECT EXISTS(SELECT FROM pg_database WHERE datname = $1)", dbName).Scan(&exists))
	s.Require().False(exists, "refusing to remove an existing database")
	t.Cleanup(func() {
		_, err := admin.Exec("DROP DATABASE IF EXISTS " + pq.QuoteIdentifier(dbName))
		require.NoError(t, err)
	})
}

func (s *ServerSuite) open(worktree, target string) *url.URL {
	s.T().Helper()
	endpoint, err := Open(s.T().Context(), s.instance, worktree, target)
	s.Require().NoError(err)
	parsed, err := url.Parse(endpoint)
	s.Require().NoError(err)
	return parsed
}

func (s *ServerSuite) TestRelaunchThroughSymlinkPreservesRows() {
	t := s.T()
	tree := t.TempDir()
	alias := filepath.Join(t.TempDir(), "alias")
	s.Require().NoError(os.Symlink(tree, alias))
	s.prepare(tree, "//app:dev")
	first := s.connect(s.open(tree, "//app:dev").String())
	_, err := first.ExecContext(t.Context(), "CREATE TABLE records AS SELECT 42 AS value")
	s.Require().NoError(err)
	s.Require().NoError(first.Close())
	second := s.connect(s.open(alias, "//app:dev").String())
	var value int
	s.Require().NoError(second.QueryRowContext(t.Context(), "SELECT value FROM records").Scan(&value))
	s.Equal(42, value)
}

func (s *ServerSuite) TestConcurrentFirstOpen() {
	t := s.T()
	tree := t.TempDir()
	s.prepare(tree, "//app:dev")
	done := make(chan error, 1)
	var first string
	go func() {
		var err error
		first, err = Open(t.Context(), s.instance, tree, "//app:dev")
		done <- err
	}()
	second, err := Open(t.Context(), s.instance, tree, "//app:dev")
	s.Require().NoError(<-done)
	s.Require().NoError(err)
	s.True(first == second)
	s.NoError(s.connect(second).PingContext(t.Context()))
}

func (s *ServerSuite) TestTargetsAndWorktreesShareOnlyTheServer() {
	tree, other := s.T().TempDir(), s.T().TempDir()
	s.prepare(tree, "//app:dev")
	s.prepare(tree, "//other:dev")
	s.prepare(other, "//app:dev")
	first := s.open(tree, "//app:dev")
	target := s.open(tree, "//other:dev")
	worktree := s.open(other, "//app:dev")
	s.Equal(first.Host, target.Host)
	s.Equal(first.Host, worktree.Host)
	s.NotEqual(first.Path, target.Path)
	s.NotEqual(first.Path, worktree.Path)
}

func (s *ServerSuite) TestRestrictedLoginCannotAccessDevDatabase() {
	t := s.T()
	tree := t.TempDir()
	s.prepare(tree, "//app:dev")
	dev := s.open(tree, "//app:dev")
	test, err := s.instance.CreateDatabase(t.Context(), []byte{})
	s.Require().NoError(err)
	t.Cleanup(func() { require.NoError(t, test.Close()) })
	login, err := url.Parse(test.URL())
	s.Require().NoError(err)
	dev.User = login.User
	s.ErrorContains(s.connect(dev.String()).PingContext(t.Context()), "permission denied")
}
