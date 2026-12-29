// Package docker starts local containers from packaged images.
package docker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

// ImageLoader identifies an immutable image and loads it locally on demand.
type ImageLoader interface {
	ImageID() string
	Load(context.Context, *client.Client) error
}

// Runtime uses a caller-owned Docker connection and one packaged image.
type Runtime struct {
	engine *client.Client
	image  ImageLoader
}

func NewRuntime(engine *client.Client, image ImageLoader) *Runtime {
	return &Runtime{engine: engine, image: image}
}

// Shared reuses a named container only when its image and ownership labels match.
func (r *Runtime) Shared(ctx context.Context, opts client.ContainerCreateOptions) (*container.InspectResponse, error) {
	if opts.Name == "" || opts.Config == nil || len(opts.Config.Labels) == 0 {
		return nil, errors.New("shared containers require a name and ownership labels")
	}
	opts.Image = r.image.ImageID()
	existing, err := r.reuse(ctx, opts)
	if !errdefs.IsNotFound(err) {
		return existing, err
	}
	created, err := r.engine.ContainerCreate(ctx, opts)
	if errdefs.IsNotFound(err) {
		if err := r.image.Load(ctx, r.engine); err != nil {
			return nil, err
		}
		created, err = r.engine.ContainerCreate(ctx, opts)
	}
	if errdefs.IsConflict(err) {
		// Docker can reserve the name before the winning container is visible.
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		for {
			existing, err := r.reuse(ctx, opts)
			if !errdefs.IsNotFound(err) {
				return existing, err
			}
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("waiting for container %s: %w", opts.Name, ctx.Err())
			case <-time.After(100 * time.Millisecond):
			}
		}
	}
	if err != nil {
		return nil, err
	}
	return r.startAndInspect(ctx, created.ID)
}

func (r *Runtime) reuse(ctx context.Context, opts client.ContainerCreateOptions) (*container.InspectResponse, error) {
	result, err := r.engine.ContainerInspect(ctx, opts.Name, client.ContainerInspectOptions{})
	if err != nil {
		return nil, err
	}
	info := &result.Container
	if err := validateOwner(info, opts.Image, opts.Config.Labels); err != nil {
		return nil, err
	}
	if info.State != nil && info.State.Running {
		return r.waitForPorts(ctx, info)
	}
	return r.startAndInspect(ctx, info.ID)
}

func validateOwner(info *container.InspectResponse, imageID string, labels map[string]string) error {
	if info.Image != imageID || info.Config == nil {
		return fmt.Errorf("unexpected image for container %s", info.ID)
	}
	for key, value := range labels {
		if actual, ok := info.Config.Labels[key]; !ok || actual != value {
			return fmt.Errorf("container %s has a different %s label", info.ID, key)
		}
	}
	return nil
}

func (r *Runtime) startAndInspect(ctx context.Context, id string) (*container.InspectResponse, error) {
	_, err := r.engine.ContainerStart(ctx, id, client.ContainerStartOptions{})
	if err != nil && !errdefs.IsNotModified(err) {
		return nil, err
	}
	result, err := r.engine.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return nil, err
	}
	return r.waitForPorts(ctx, &result.Container)
}

// Docker can report a running container before publishing its host ports.
func (r *Runtime) waitForPorts(ctx context.Context, info *container.InspectResponse) (*container.InspectResponse, error) {
	if info.HostConfig == nil {
		return nil, fmt.Errorf("missing host configuration for %s", info.ID)
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for port := range info.HostConfig.PortBindings {
		for info.NetworkSettings == nil || len(info.NetworkSettings.Ports[port]) == 0 {
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("waiting for %s on %s: %w", port, info.ID, ctx.Err())
			case <-time.After(100 * time.Millisecond):
			}
			result, err := r.engine.ContainerInspect(ctx, info.ID, client.ContainerInspectOptions{})
			if err != nil {
				return nil, err
			}
			info = &result.Container
		}
	}
	return info, nil
}
