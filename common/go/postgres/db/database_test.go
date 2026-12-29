package db_test

import (
	"database/sql"
	"net/url"
	"testing"

	"github.com/ayush0624/monorepo/common/go/postgres/db"
	postgrestest "github.com/ayush0624/monorepo/common/go/postgres/testing"
	"github.com/stretchr/testify/require"
)

func TestCloseDropsOnlyCreatedDatabase(t *testing.T) {
	survivor := postgrestest.New(t)
	endpoint, err := url.Parse(survivor.URL())
	require.NoError(t, err)
	temporary, err := db.Create(t.Context(), *endpoint)
	require.NoError(t, err)
	require.NoError(t, temporary.Close())

	removed, err := url.Parse(temporary.URL())
	require.NoError(t, err)
	conn, err := sql.Open("postgres", survivor.URL())
	require.NoError(t, err)
	defer conn.Close()
	var exists bool
	err = conn.QueryRowContext(t.Context(), "SELECT EXISTS(SELECT FROM pg_database WHERE datname = $1)", removed.Path[1:]).Scan(&exists)
	require.NoError(t, err)
	require.False(t, exists)
}
