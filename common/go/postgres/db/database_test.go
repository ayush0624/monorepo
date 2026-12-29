package db_test

import (
	"database/sql"
	"net/url"
	"testing"

	"github.com/ayush0624/monorepo/common/go/postgres/db"
	postgrestest "github.com/ayush0624/monorepo/common/go/postgres/testing"
	"github.com/stretchr/testify/suite"
)

type DatabaseSuite struct {
	suite.Suite
	endpoint *url.URL
}

func TestDatabase(t *testing.T) { suite.Run(t, new(DatabaseSuite)) }

func (s *DatabaseSuite) SetupTest() {
	endpoint, err := url.Parse(postgrestest.NewDatabase(s.T()).URL())
	s.Require().NoError(err)
	s.endpoint = endpoint
}

func (s *DatabaseSuite) open(endpoint string) *sql.DB {
	s.T().Helper()
	conn, err := sql.Open("postgres", endpoint)
	s.Require().NoError(err)
	s.T().Cleanup(func() { conn.Close() })
	return conn
}

func (s *DatabaseSuite) TestCloseReclaimsDatabaseAndLoginWithOpenConnection() {
	ctx := s.T().Context()
	database, err := db.Create(ctx, *s.endpoint, []byte{})
	s.Require().NoError(err)
	conn := s.open(database.URL())
	var name, role string
	queryErr := conn.QueryRowContext(ctx, "SELECT current_database(), current_user").Scan(&name, &role)
	s.Require().NoError(database.Close())
	s.Require().NoError(queryErr)
	admin := s.open(s.endpoint.String())
	var exists bool
	err = admin.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM pg_database WHERE datname=$1)
        OR EXISTS(SELECT FROM pg_roles WHERE rolname=$2)`, name, role).Scan(&exists)
	s.Require().NoError(err)
	s.False(exists)
}

func (s *DatabaseSuite) TestSchemaLoginCannotAccessSibling() {
	ctx := s.T().Context()
	database, err := db.Create(ctx, *s.endpoint, []byte("CREATE TABLE records (id int)"))
	s.Require().NoError(err)
	s.T().Cleanup(func() { s.NoError(database.Close()) })
	target, err := url.Parse(database.URL())
	s.Require().NoError(err)
	target.Path = s.endpoint.Path
	s.ErrorContains(s.open(target.String()).PingContext(ctx), "permission denied")
}

func (s *DatabaseSuite) TestInvalidSchemaFails() {
	database, err := db.Create(s.T().Context(), *s.endpoint, []byte("CREATE TABLE"))
	s.ErrorContains(err, "install Postgres schema")
	s.Nil(database)
}
