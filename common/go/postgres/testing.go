package postgres

import (
	"fmt"
	"strings"
	"testing"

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
	runtime, err := NewLocalRuntime(engine)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("monorepo-postgres-test-%.12s", strings.TrimPrefix(runtime.containers.ImageID(), "sha256:"))
	server, err := runtime.Start(t.Context(), Options{
		Name: name, Shared: true,
		Labels: map[string]string{"monorepo.postgres.test": "true"},
	})
	if err != nil {
		t.Fatal(err)
	}
	database, err := db.Create(t.Context(), server.endpoint)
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
