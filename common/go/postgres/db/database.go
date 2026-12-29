// Package db manages isolated databases on an existing Postgres server.
package db

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/lib/pq"
)

// Database is a disposable database on an existing server.
type Database struct {
	endpoint url.URL
	admin    *sql.DB
	role     string
}

func (d *Database) URL() string { return d.endpoint.String() }

// Create makes an empty administrative database for a nil schema. Otherwise
// it installs the supplied SQL and returns a restricted application login.
func Create(ctx context.Context, endpoint url.URL, schema []byte) (*Database, error) {
	admin, err := sql.Open("postgres", endpoint.String())
	if err != nil {
		return nil, err
	}
	// Release the admin connection while the caller uses the database.
	admin.SetMaxIdleConns(0)
	name := "tmp_" + strings.ToLower(rand.Text())
	identifier := pq.QuoteIdentifier(name)
	statement := "CREATE DATABASE " + identifier + " ALLOW_CONNECTIONS false"
	if _, err := admin.ExecContext(ctx, statement); err != nil {
		admin.Close()
		return nil, fmt.Errorf("create temporary database: %w", err)
	}
	endpoint.Path = "/" + name
	database := &Database{endpoint: endpoint, admin: admin}
	// Restrict access before accepting logins.
	if _, err := admin.ExecContext(ctx, "REVOKE ALL ON DATABASE "+identifier+" FROM PUBLIC; ALTER DATABASE "+identifier+" ALLOW_CONNECTIONS true"); err != nil {
		return nil, errors.Join(err, database.Close())
	}
	if schema != nil {
		if err := database.install(ctx, schema); err != nil {
			return nil, errors.Join(fmt.Errorf("install Postgres schema: %w", err), database.Close())
		}
	}
	return database, nil
}

func (d *Database) name() string { return strings.TrimPrefix(d.endpoint.Path, "/") }

// Close drops this database without stopping the shared server.
func (d *Database) Close() error {
	defer d.admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if d.role != "" {
		var count int
		err := d.admin.QueryRowContext(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname = $1 AND backend_type = 'client backend'", d.name()).Scan(&count)
		if err == nil && count > 0 {
			log.Printf("Dropping Postgres database %s with %d open connections", d.name(), count)
		}
	}
	_, err := d.admin.ExecContext(ctx, "DROP DATABASE "+pq.QuoteIdentifier(d.name())+" WITH (FORCE)")
	if d.role != "" {
		_, roleErr := d.admin.ExecContext(ctx, "DROP ROLE "+pq.QuoteIdentifier(d.role))
		err = errors.Join(err, roleErr)
	}
	return err
}

// Generate the password inside Postgres so it never appears in client SQL.
// The function is private to the provisioning session and vanishes on close.
const createLogin = `
CREATE FUNCTION pg_temp.create_login(username text) RETURNS text LANGUAGE plpgsql AS $$
DECLARE
    secret text := gen_random_uuid()::text;
BEGIN
    EXECUTE format('CREATE ROLE %I LOGIN PASSWORD %L', username, secret);
    EXECUTE format('GRANT CONNECT ON DATABASE %I TO %I', current_database(), username);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO %I', username);
    EXECUTE format('GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO %I', username);
    RETURN secret;
END $$`

func (d *Database) install(ctx context.Context, schema []byte) error {
	conn, err := sql.Open("postgres", d.URL())
	if err != nil {
		return err
	}
	defer conn.Close()
	if script := strings.TrimSpace(string(schema)); script != "" {
		if _, err := conn.ExecContext(ctx, script); err != nil {
			return err
		}
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, createLogin); err != nil {
		return err
	}
	role := "app_" + strings.ToLower(rand.Text())
	var password string
	if err = tx.QueryRowContext(ctx, "SELECT pg_temp.create_login($1)", role).Scan(&password); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	d.role = role
	d.endpoint.User = url.UserPassword(role, password)
	return nil
}
