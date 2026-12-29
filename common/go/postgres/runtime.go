package postgres

import (
	"context"
	"crypto/rand"
	"net/netip"

	"github.com/ayush0624/monorepo/common/go/docker"
	"github.com/ayush0624/monorepo/common/go/docker/loader"
	"github.com/ayush0624/monorepo/common/go/runfiles"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

// Containers supplies the container lifecycle used by Postgres.
type Containers interface {
	ImageID() string
	Start(context.Context, client.ContainerCreateOptions) (*container.InspectResponse, error)
	Shared(context.Context, client.ContainerCreateOptions) (*container.InspectResponse, error)
	Remove(string) error
}

type Runtime struct{ containers Containers }

func NewRuntime(containers Containers) *Runtime {
	return &Runtime{containers: containers}
}

func packagedImage() (*loader.Loader, error) {
	archive, err := runfiles.Path("monorepo/bazel/postgres/image/load/tarball.tar")
	if err != nil {
		return nil, err
	}
	idFile, err := runfiles.Path("monorepo/bazel/postgres/image/image.id")
	if err != nil {
		return nil, err
	}
	return loader.New(archive, idFile)
}

func NewLocalRuntime(engine *client.Client) (*Runtime, error) {
	image, err := packagedImage()
	if err != nil {
		return nil, err
	}
	return NewRuntime(docker.NewRuntime(engine, image)), nil
}

func postgresPort() network.Port {
	port, _ := network.PortFrom(5432, network.TCP)
	return port
}

// MajorVersion must match the pinned image and its volume layout.
const MajorVersion = "18"

// Options describes a server. The zero value creates a disposable instance.
type Options struct {
	Name     string
	Password string
	Volume   string
	Labels   map[string]string
	Shared   bool
}

func (o Options) serverOptions() client.ContainerCreateOptions {
	if o.Password == "" {
		o.Password = rand.Text()
	}

	port := postgresPort()
	opts := client.ContainerCreateOptions{
		Name: o.Name,
		Config: &container.Config{
			Env:          []string{"POSTGRES_PASSWORD=" + o.Password},
			Labels:       o.Labels,
			ExposedPorts: network.PortSet{port: {}},
		},
		HostConfig: &container.HostConfig{
			AutoRemove:   o.Shared,
			PortBindings: network.PortMap{port: {{HostIP: netip.MustParseAddr("127.0.0.1")}}},
		},
	}
	if o.Volume != "" {
		opts.HostConfig.Mounts = []mount.Mount{{Type: mount.TypeVolume, Source: o.Volume, Target: "/var/lib/postgresql"}}
	}
	return opts
}
