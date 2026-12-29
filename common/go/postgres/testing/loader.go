// Package postgrestest provisions isolated databases for Go tests.
package postgrestest

import (
	"os"
	"testing"

	"github.com/ayush0624/monorepo/common/go/postgres"
	"github.com/ayush0624/monorepo/common/go/postgres/db"
	"github.com/ayush0624/monorepo/common/go/runfiles"
	"github.com/moby/moby/client"
)

// NewDatabase creates a fresh database and registers its cleanup. Supply a
// workspace-relative .schema.sql runfile for a restricted application login,
// or omit it for an empty database with administrative access.
func NewDatabase(t testing.TB, schema ...string) *db.Database {
	t.Helper()
	var script []byte
	if len(schema) > 1 {
		t.Fatal("NewDatabase accepts at most one schema runfile")
	}
	if len(schema) == 1 {
		path, err := runfiles.Path("monorepo/" + schema[0])
		if err != nil {
			t.Fatal(err)
		}
		script, err = os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
	}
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
	database, err := server.CreateDatabase(t.Context(), script)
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
