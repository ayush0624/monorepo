// Package database manages a persistent Postgres instance per devserver target and worktree.
package database

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/ayush0624/monorepo/common/go/postgres"
	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"
)

// Config identifies a single devserver and its private credential directory.
type Config struct {
	Worktree string
	Target   string
	StateDir string
}

func (d Config) name() (string, error) {
	if d.Worktree == "" || d.Target == "" || d.StateDir == "" {
		return "", errors.New("persistent Postgres requires a worktree, target and state directory")
	}
	root, err := filepath.Abs(d.Worktree)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	key := sha256.Sum256([]byte(root + "\x00" + d.Target))
	return fmt.Sprintf("monorepo-postgres-dev-%x", key[:12]), nil
}

type Server struct {
	runtime *postgres.Runtime
	data    volume
	target  string
}

// New uses the same Docker daemon for volume checks and container startup.
func New(engine *client.Client, config Config) (*Server, error) {
	name, err := config.name()
	if err != nil {
		return nil, err
	}
	runtime, err := postgres.NewLocalRuntime(engine)
	if err != nil {
		return nil, err
	}
	return &Server{
		runtime: runtime,
		target:  config.Target,
		data:    volume{engine: engine, name: name, passwordFile: filepath.Join(config.StateDir, name+".password")},
	}, nil
}

// Start opens the database exclusively. Closing the instance retains its data.
func (s *Server) Start(ctx context.Context) (*postgres.Instance, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	password, err := s.data.open(ctx)
	if err != nil {
		return nil, err
	}
	instance, err := s.runtime.Start(ctx, postgres.Options{
		Name:     s.data.name,
		Volume:   s.data.name,
		Password: password,
		Labels:   s.data.labels(),
	})
	if errdefs.IsConflict(err) {
		return nil, fmt.Errorf("Postgres for %s is already in use by %s: %w", s.target, s.data.name, err)
	}
	return instance, err
}
