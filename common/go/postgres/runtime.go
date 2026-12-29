package postgres

import (
	"context"
	"crypto/rand"
	"net/netip"

	"github.com/ayush0624/monorepo/common/go/docker"
	"github.com/ayush0624/monorepo/common/go/docker/loader"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

// Containers supplies the container lifecycle used by Postgres.
type Containers interface {
	ImageID() string
	Start(context.Context, client.ContainerCreateOptions) (*container.InspectResponse, error)
	Remove(string) error
}

type Runtime struct{ containers Containers }

func NewRuntime(containers Containers) *Runtime {
	return &Runtime{containers: containers}
}

const imageArchive = "monorepo/bazel/postgres/image/load/tarball.tar"

func NewLocalRuntime(engine *client.Client) (*Runtime, error) {
	image, err := loader.New(imageArchive)
	if err != nil {
		return nil, err
	}
	return NewRuntime(docker.NewRuntime(engine, image)), nil
}

func postgresPort() network.Port {
	port, _ := network.PortFrom(5432, network.TCP)
	return port
}

func serverOptions() client.ContainerCreateOptions {
	port := postgresPort()
	return client.ContainerCreateOptions{
		Config: &container.Config{
			Env:          []string{"POSTGRES_PASSWORD=" + rand.Text()},
			ExposedPorts: network.PortSet{port: {}},
		},
		HostConfig: &container.HostConfig{
			AutoRemove:   true,
			PortBindings: network.PortMap{port: {{HostIP: netip.MustParseAddr("127.0.0.1")}}},
		},
	}
}
