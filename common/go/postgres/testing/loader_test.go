package postgrestest

import (
	"context"
	"database/sql"
	"net/url"
	"testing"

	"github.com/stretchr/testify/suite"
)

const schema = "bazel/postgres/testing/database.schema.sql"

type LoaderSuite struct {
	suite.Suite
}

func TestLoader(t *testing.T) { suite.Run(t, new(LoaderSuite)) }

func (s *LoaderSuite) TestEmptyDatabasesShareServer() {
	first, err := url.Parse(NewDatabase(s.T()).URL())
	s.Require().NoError(err)
	second, err := url.Parse(NewDatabase(s.T()).URL())
	s.Require().NoError(err)
	s.Equal("127.0.0.1", first.Hostname())
	s.NotEmpty(first.Port())
	s.Equal(first.Host, second.Host)
	s.NotEqual(first.Path, second.Path)
}

func (s *LoaderSuite) open() *sql.DB {
	t := s.T()
	t.Helper()
	database := NewDatabase(t, schema)
	conn, err := sql.Open("postgres", database.URL())
	s.Require().NoError(err)
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	return conn
}

func insertNote(ctx context.Context, conn *sql.DB, done chan<- error) {
	_, err := conn.ExecContext(ctx, "INSERT INTO notes (id, body) VALUES (1, 'shared')")
	done <- err
}

func (s *LoaderSuite) TestConcurrentCommitsStayIsolated() {
	first, second := s.open(), s.open()
	ctx := s.T().Context()
	done := make(chan error, 2)
	go insertNote(ctx, first, done)
	go insertNote(ctx, second, done)
	firstErr, secondErr := <-done, <-done
	s.Require().NoError(firstErr)
	s.Require().NoError(secondErr)
	var count int
	s.Require().NoError(s.open().QueryRowContext(ctx, "SELECT count(*) FROM notes").Scan(&count))
	s.Zero(count)
}

func (s *LoaderSuite) TestSchemaHasSequencesWithoutMigrationHistory() {
	conn := s.open()
	var id int
	var noHistory bool
	err := conn.QueryRowContext(s.T().Context(), "INSERT INTO notes (body) VALUES ('note') RETURNING id, to_regclass('alembic_version') IS NULL").Scan(&id, &noHistory)
	s.Require().NoError(err)
	s.Equal(1, id)
	s.True(noHistory)
}
