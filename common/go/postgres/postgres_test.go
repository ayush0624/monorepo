package postgres

import (
	"context"
	"net/url"
	"testing"
	"time"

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
	packaged, err := packagedImage()
	s.Require().NoError(err)
	ctx := s.T().Context()
	s.Require().NoError(packaged.Load(ctx, s.engine))
	image, err := s.engine.ImageInspect(ctx, "monorepo/postgres:dev")
	s.Require().NoError(err)
	s.Equal(packaged.ImageID(), image.ID)
	s.Contains(image.Config.Env, "PG_MAJOR="+MajorVersion)
}

func (s *PostgresSuite) TestReadinessRejectsInvalidCredentials() {
	runtime, err := NewLocalRuntime(s.engine)
	s.Require().NoError(err)
	server, err := runtime.Shared(s.T().Context())
	s.Require().NoError(err)
	endpoint := server.endpoint
	endpoint.User = url.UserPassword("postgres", "incorrect")
	ctx, cancel := context.WithTimeout(s.T().Context(), time.Second)
	defer cancel()
	s.ErrorIs(waitReady(ctx, endpoint.String()), context.DeadlineExceeded)
}
