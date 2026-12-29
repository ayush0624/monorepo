package postgrestest

import (
	"database/sql"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParallelDatabasesShareServer(t *testing.T) {
	var first, second *url.URL
	require.True(t, t.Run("concurrent clients", func(t *testing.T) {
		t.Run("first", func(t *testing.T) {
			t.Parallel()
			first = createDatabaseWithTable(t)
		})
		t.Run("second", func(t *testing.T) {
			t.Parallel()
			second = createDatabaseWithTable(t)
		})
	}))
	require.Equal(t, "127.0.0.1", first.Hostname())
	require.NotEmpty(t, first.Port())
	require.Equal(t, first.Host, second.Host)
	require.NotEqual(t, first.Path, second.Path)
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
