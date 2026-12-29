package postgres

import (
	"context"
	"database/sql"
	"net/url"
	"testing"
	"time"

	"github.com/ayush0624/monorepo/common/go/docker/loader"
	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type PostgresSuite struct{ suite.Suite }

func TestPostgres(t *testing.T) { suite.Run(t, new(PostgresSuite)) }

func (s *PostgresSuite) TestParallelDatabasesShareServer() {
	var first, second *url.URL
	s.Require().True(s.T().Run("concurrent clients", func(t *testing.T) {
		t.Run("first", func(t *testing.T) {
			t.Parallel()
			first = createDatabaseWithTable(t)
		})
		t.Run("second", func(t *testing.T) {
			t.Parallel()
			second = createDatabaseWithTable(t)
		})
	}))
	s.Equal("127.0.0.1", first.Hostname())
	s.NotEmpty(first.Port())
	s.Equal(first.Host, second.Host)
	s.NotEqual(first.Path, second.Path)
}

func createDatabaseWithTable(t *testing.T) *url.URL {
	t.Helper()
	database := New(t)
	db, err := sql.Open("postgres", database.URL())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	_, err = db.ExecContext(t.Context(), "CREATE TABLE isolated (id integer)")
	require.NoError(t, err)
	endpoint, err := url.Parse(database.URL())
	require.NoError(t, err)
	return endpoint
}

func (s *PostgresSuite) TestLoadPinnedPostgresImage() {
	engine, err := client.New(client.FromEnv)
	s.Require().NoError(err)
	defer engine.Close()
	packaged, err := loader.New(imageArchive)
	s.Require().NoError(err)
	ctx := s.T().Context()
	s.Require().NoError(packaged.Load(ctx, engine))
	image, err := engine.ImageInspect(ctx, "monorepo/postgres:dev")
	s.Require().NoError(err)
	s.Equal(packaged.ImageID(), image.ID)
	s.Contains(image.Config.Env, "PG_MAJOR="+MajorVersion)
}

func (s *PostgresSuite) TestReadinessRejectsInvalidCredentials() {
	database := New(s.T())
	endpoint, err := url.Parse(database.URL())
	s.Require().NoError(err)
	endpoint.User = url.UserPassword("postgres", "incorrect")
	ctx, cancel := context.WithTimeout(s.T().Context(), time.Second)
	defer cancel()
	s.ErrorIs(waitReady(ctx, endpoint.String()), context.DeadlineExceeded)
}

func (s *PostgresSuite) TestDedicatedServerIsRemovedOnClose() {
	engine, err := client.New(client.FromEnv)
	s.Require().NoError(err)
	defer engine.Close()
	runtime, err := NewLocalRuntime(engine)
	s.Require().NoError(err)
	ctx := s.T().Context()
	server, err := runtime.Start(ctx, Options{})
	s.Require().NoError(err)
	s.Require().NoError(server.Close())
	_, err = engine.ContainerInspect(ctx, server.id, client.ContainerInspectOptions{})
	s.True(errdefs.IsNotFound(err), "inspect after close: %v", err)
}
