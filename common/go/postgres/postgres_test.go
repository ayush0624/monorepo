package postgres

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/ayush0624/monorepo/common/go/docker/loader"
	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/suite"
)

type PostgresSuite struct {
	suite.Suite
	engine *client.Client
}

func (s *PostgresSuite) SetupTest() {
	engine, err := client.New(client.FromEnv)
	s.Require().NoError(err)
	s.engine = engine
	s.T().Cleanup(func() { engine.Close() })
}

func TestPostgres(t *testing.T) { suite.Run(t, new(PostgresSuite)) }

func (s *PostgresSuite) TestLoadPinnedPostgresImage() {
	packaged, err := loader.New(imageArchive)
	s.Require().NoError(err)
	ctx := s.T().Context()
	s.Require().NoError(packaged.Load(ctx, s.engine))
	image, err := s.engine.ImageInspect(ctx, "monorepo/postgres:dev")
	s.Require().NoError(err)
	s.Equal(packaged.ImageID(), image.ID)
	s.Contains(image.Config.Env, "PG_MAJOR="+MajorVersion)
}

func (s *PostgresSuite) TestSharedRequiresPurpose() {
	runtime, err := NewLocalRuntime(s.engine)
	s.Require().NoError(err)
	_, err = runtime.Shared(s.T().Context(), "")
	s.ErrorContains(err, "purpose")
}

func (s *PostgresSuite) TestReadinessRejectsInvalidCredentials() {
	runtime, err := NewLocalRuntime(s.engine)
	s.Require().NoError(err)
	server, err := runtime.Shared(s.T().Context(), "test")
	s.Require().NoError(err)
	endpoint := server.endpoint
	endpoint.User = url.UserPassword("postgres", "incorrect")
	ctx, cancel := context.WithTimeout(s.T().Context(), time.Second)
	defer cancel()
	s.ErrorIs(waitReady(ctx, endpoint.String()), context.DeadlineExceeded)
}

func (s *PostgresSuite) TestDedicatedServerIsRemovedOnClose() {
	runtime, err := NewLocalRuntime(s.engine)
	s.Require().NoError(err)
	ctx := s.T().Context()
	server, err := runtime.Start(ctx, Options{})
	s.Require().NoError(err)
	s.Require().NoError(server.Close())
	_, err = s.engine.ContainerInspect(ctx, server.id, client.ContainerInspectOptions{})
	s.True(errdefs.IsNotFound(err), "inspect after close: %v", err)
}
