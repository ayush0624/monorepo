package postgres

import (
	"context"
	"crypto/rand"
	"net/netip"

	"github.com/ayush0624/monorepo/common/go/docker"
	"github.com/ayush0624/monorepo/common/go/docker/loader"
	"github.com/ayush0624/monorepo/common/go/runfiles"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
)

// Containers supplies the container lifecycle used by Postgres.
type Containers interface {
	Shared(context.Context, client.ContainerCreateOptions) (*container.InspectResponse, error)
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

// The fixed name and ownership label must match the Python and Swift loaders.
// Keep the container and its Postgres data volume across stop/start cycles.
func serverOptions() client.ContainerCreateOptions {
	port := postgresPort()
	return client.ContainerCreateOptions{
		Name: "monorepo-postgres",
		Config: &container.Config{
			Env:          []string{"POSTGRES_PASSWORD=" + rand.Text()},
			Labels:       map[string]string{"monorepo.postgres.shared": "true"},
			ExposedPorts: network.PortSet{port: {}},
		},
		HostConfig: &container.HostConfig{
			PortBindings: network.PortMap{port: {{HostIP: netip.MustParseAddr("127.0.0.1")}}},
		},
	}
}
