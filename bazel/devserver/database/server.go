// Package database opens a persistent development database on shared Postgres.
package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"

	"github.com/ayush0624/monorepo/common/go/postgres"
	"github.com/lib/pq"
)

func name(worktree, target string) (string, error) {
	if worktree == "" || target == "" {
		return "", errors.New("devserver requires a worktree and target")
	}
	root, err := filepath.Abs(worktree)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	key := sha256.Sum256([]byte(root + "\x00" + target))
	return fmt.Sprintf("dev_%x", key[:12]), nil
}

// Open creates the database once per worktree and target. Closing the admin
// session releases the creation lock, leaving the database for future launches.
func Open(ctx context.Context, instance *postgres.Instance, worktree, target string) (string, error) {
	dbName, err := name(worktree, target)
	if err != nil {
		return "", err
	}
	endpoint, err := url.Parse(instance.URL())
	if err != nil {
		return "", err
	}
	admin, err := sql.Open("postgres", instance.URL())
	if err != nil {
		return "", err
	}
	defer admin.Close()
	conn, err := admin.Conn(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	// CREATE DATABASE cannot run in a transaction and has no IF NOT EXISTS.
	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock(hashtextextended($1, 0))", dbName); err != nil {
		return "", err
	}
	var exists bool
	if err := conn.QueryRowContext(ctx, "SELECT EXISTS (SELECT FROM pg_database WHERE datname = $1)", dbName).Scan(&exists); err != nil {
		return "", err
	}
	identifier := pq.QuoteIdentifier(dbName)
	if !exists {
		if _, err := conn.ExecContext(ctx, "CREATE DATABASE "+identifier+" ALLOW_CONNECTIONS false"); err != nil {
			return "", err
		}
	}
	// Repeat after an interrupted initialization. Test logins should never
	// inherit CONNECT privileges on development databases.
	if _, err := conn.ExecContext(ctx, "REVOKE ALL ON DATABASE "+identifier+" FROM PUBLIC; ALTER DATABASE "+identifier+" ALLOW_CONNECTIONS true"); err != nil {
		return "", err
	}
	endpoint.Path = "/" + dbName
	return endpoint.String(), nil
}
