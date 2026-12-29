package database

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/ayush0624/monorepo/common/go/postgres"
	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"
)

type volumeClient interface {
	VolumeInspect(context.Context, string, client.VolumeInspectOptions) (client.VolumeInspectResult, error)
	VolumeCreate(context.Context, client.VolumeCreateOptions) (client.VolumeCreateResult, error)
}

type volume struct {
	engine       volumeClient
	name         string
	passwordFile string
}

func (v volume) labels() map[string]string {
	return map[string]string{
		"monorepo.postgres.dev":   v.name,
		"monorepo.postgres.major": postgres.MajorVersion,
	}
}

func (v volume) open(ctx context.Context) (string, error) {
	existing, err := v.engine.VolumeInspect(ctx, v.name, client.VolumeInspectOptions{})
	if errdefs.IsNotFound(err) {
		return v.create(ctx)
	}
	if err != nil {
		return "", err
	}
	if err := v.validate(existing.Volume.Labels); err != nil {
		return "", err
	}
	return readPassword(v.passwordFile)
}

func (v volume) create(ctx context.Context) (string, error) {
	password, err := createPassword(v.passwordFile)
	if err != nil {
		return "", err
	}
	created, err := v.engine.VolumeCreate(ctx, client.VolumeCreateOptions{Name: v.name, Labels: v.labels()})
	if err != nil {
		// A lost response can still mean Docker created the volume. Keep credentials if uncertain.
		check, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, inspectErr := v.engine.VolumeInspect(check, v.name, client.VolumeInspectOptions{})
		if errdefs.IsNotFound(inspectErr) {
			err = errors.Join(err, os.Remove(v.passwordFile))
		}
		return "", fmt.Errorf("create volume %s: %w", v.name, err)
	}
	// Docker can return an existing volume if another process won the race.
	if err := v.validate(created.Volume.Labels); err != nil {
		return "", err
	}
	return password, nil
}

func (v volume) validate(labels map[string]string) error {
	for key, value := range v.labels() {
		if labels[key] != value {
			return fmt.Errorf("refusing volume %s: check ownership and Postgres major version", v.name)
		}
	}
	return nil
}
