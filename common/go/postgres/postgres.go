// Package postgres manages PostgreSQL servers.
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

// Instance is a ready PostgreSQL server. Shared servers outlive their callers.
type Instance struct {
	containers Containers
	id         string
	endpoint   url.URL
	shared     bool
}

func (i *Instance) URL() string { return i.endpoint.String() }
func (i *Instance) Close() error {
	if i.shared {
		return nil
	}
	return i.containers.Remove(i.id)
}

// CreateDatabase creates a disposable database on this instance.
func (i *Instance) CreateDatabase(ctx context.Context, schema []byte) (*db.Database, error) {
	return db.Create(ctx, i.endpoint, schema)
}

// Shared reuses one container per purpose and pinned image.
func (r *Runtime) Shared(ctx context.Context, purpose string) (*Instance, error) {
	if purpose == "" {
		return nil, errors.New("a shared Postgres server requires a purpose")
	}
	digest := strings.TrimPrefix(r.containers.ImageID(), "sha256:")
	return r.Start(ctx, Options{
		Name:   fmt.Sprintf("monorepo-postgres-%s-%.12s", purpose, digest),
		Shared: true,
		Labels: map[string]string{"monorepo.postgres." + purpose: "true"},
	})
}

// Start waits for an authenticated connection before returning.
func (r *Runtime) Start(ctx context.Context, options Options) (*Instance, error) {
	if options.Volume != "" && options.Password == "" {
		return nil, errors.New("a named Postgres volume requires a stable password")
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	start := r.containers.Start
	if options.Shared {
		start = r.containers.Shared
	}
	server, err := start(ctx, options.serverOptions())
	if err != nil {
		return nil, err
	}
	instance := &Instance{containers: r.containers, id: server.ID, shared: options.Shared}
	instance.endpoint, err = connect(ctx, server)
	if err != nil {
		return nil, errors.Join(err, instance.Close())
	}
	return instance, nil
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
