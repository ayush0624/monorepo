// Package db manages isolated databases on an existing Postgres server.
package db

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/lib/pq"
)

// Database is a single test's database on the shared test server.
type Database struct {
	endpoint url.URL
	admin    *sql.DB
}

func (d *Database) URL() string { return d.endpoint.String() }

// Create makes a disposable database using the supplied administrative endpoint.
func Create(ctx context.Context, endpoint url.URL) (*Database, error) {
	admin, err := sql.Open("postgres", endpoint.String())
	if err != nil {
		return nil, err
	}
	// Avoid holding a second connection open throughout every parallel test.
	admin.SetMaxIdleConns(0)
	name := "test_" + strings.ToLower(rand.Text())
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+pq.QuoteIdentifier(name)); err != nil {
		admin.Close()
		return nil, fmt.Errorf("create test database: %w", err)
	}
	endpoint.Path = "/" + name
	return &Database{endpoint: endpoint, admin: admin}, nil
}

// Close drops this database without stopping the shared server.
func (d *Database) Close() error {
	defer d.admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	name := strings.TrimPrefix(d.endpoint.Path, "/")
	_, err := d.admin.ExecContext(ctx, "DROP DATABASE "+pq.QuoteIdentifier(name)+" WITH (FORCE)")
	return err
}
