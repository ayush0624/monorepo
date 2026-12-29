// Package postgrestest provisions isolated databases for Go tests.
package postgrestest

import (
	"testing"

	"github.com/ayush0624/monorepo/common/go/postgres"
	"github.com/ayush0624/monorepo/common/go/postgres/db"
	"github.com/moby/moby/client"
)

// New gives the test a fresh database on the shared server and drops it at cleanup.
func New(t testing.TB) *db.Database {
	t.Helper()
	engine, err := client.New(client.FromEnv)
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	runtime, err := postgres.NewLocalRuntime(engine)
	if err != nil {
		t.Fatal(err)
	}
	server, err := runtime.Shared(t.Context(), "test")
	if err != nil {
		t.Fatal(err)
	}
	database, err := server.CreateDatabase(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("drop test database: %v", err)
		}
	})
	return database
}
