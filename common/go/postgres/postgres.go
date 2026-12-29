// Package postgres manages disposable PostgreSQL containers and databases.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/ayush0624/monorepo/common/go/postgres/db"
	"github.com/lib/pq"
	"github.com/moby/moby/api/types/container"
)

// Instance owns a dedicated container and its anonymous volumes.
type Instance struct {
	containers Containers
	id         string
	endpoint   url.URL
}

func (i *Instance) URL() string  { return i.endpoint.String() }
func (i *Instance) Close() error { return i.containers.Remove(i.id) }

// Start creates a dedicated server and waits for an authenticated query.
func (r *Runtime) Start(ctx context.Context) (*Instance, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	server, err := r.containers.Start(ctx, serverOptions())
	if err != nil {
		return nil, err
	}
	endpoint, err := connect(ctx, server)
	if err != nil {
		return nil, errors.Join(err, r.containers.Remove(server.ID))
	}
	return &Instance{containers: r.containers, id: server.ID, endpoint: endpoint}, nil
}

// NewDatabase creates a fresh database on the shared test server.
func (r *Runtime) NewDatabase(ctx context.Context) (*db.Database, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	name := fmt.Sprintf("monorepo-postgres-test-%.12s", strings.TrimPrefix(r.containers.ImageID(), "sha256:"))
	settings := serverOptions()
	settings.Name = name
	settings.Config.Labels = map[string]string{"monorepo.postgres.test": "true"}
	server, err := r.containers.Start(ctx, settings)
	if err != nil {
		return nil, err
	}
	endpoint, err := connect(ctx, server)
	if err != nil {
		return nil, err
	}
	return db.Create(ctx, endpoint)
}

func connect(ctx context.Context, server *container.InspectResponse) (url.URL, error) {
	if server.NetworkSettings == nil || server.Config == nil {
		return url.URL{}, errors.New("missing Postgres container settings")
	}
	bindings := server.NetworkSettings.Ports[postgresPort()]
	if len(bindings) != 1 || !bindings[0].HostIP.IsLoopback() || bindings[0].HostPort == "" {
		return url.URL{}, fmt.Errorf("expected a loopback Postgres port, got %v", bindings)
	}
	var password string
	for _, entry := range server.Config.Env {
		if value, ok := strings.CutPrefix(entry, "POSTGRES_PASSWORD="); ok {
			password = value
			break
		}
	}
	if password == "" {
		return url.URL{}, errors.New("missing Postgres credentials")
	}
	endpoint := url.URL{
		Scheme:   "postgresql",
		User:     url.UserPassword("postgres", password),
		Host:     net.JoinHostPort(bindings[0].HostIP.String(), bindings[0].HostPort),
		Path:     "/postgres",
		RawQuery: "sslmode=disable",
	}
	return endpoint, waitReady(ctx, endpoint.String())
}

func waitReady(ctx context.Context, databaseURL string) error {
	connector, err := pq.NewConnector(databaseURL)
	if err != nil {
		return err
	}
	db := sql.OpenDB(connector)
	defer db.Close()

	retry := time.NewTicker(200 * time.Millisecond)
	defer retry.Stop()
	for {
		var result int
		err := db.QueryRowContext(ctx, "SELECT 1").Scan(&result)
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for Postgres: %w (last query: %v)", ctx.Err(), err)
		case <-retry.C:
		}
	}
}
