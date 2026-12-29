// Package loader imports packaged image archives into Docker.
package loader

import (
	"archive/tar"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ayush0624/monorepo/common/go/runfiles"
	"github.com/moby/moby/client"
	"github.com/moby/moby/client/pkg/jsonmessage"
)

type Loader struct {
	imageID string
	path    string
}

type imageManifest struct {
	Config string `json:"Config"`
}

// New resolves an uncompressed single-image Docker archive from runfiles.
func New(path string) (*Loader, error) {
	archive, err := runfiles.Path(path)
	if err != nil {
		return nil, err
	}
	return open(archive)
}

func open(path string) (*Loader, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Reading from a seekable file lets tar skip layers before the manifest.
	reader := tar.NewReader(file)
	for {
		header, err := reader.Next()
		if err != nil {
			return nil, fmt.Errorf("find manifest.json in %s: %w", path, err)
		}
		if header.Name == "manifest.json" {
			break
		}
	}
	var images []imageManifest
	if err := json.NewDecoder(reader).Decode(&images); err != nil {
		return nil, fmt.Errorf("decode image manifest: %w", err)
	}
	if len(images) != 1 || !strings.HasPrefix(images[0].Config, "blobs/sha256/") {
		return nil, fmt.Errorf("expected one image in %s", path)
	}
	// Docker identifies the image by the digest of its config.
	imageID := "sha256:" + strings.TrimPrefix(images[0].Config, "blobs/sha256/")
	return &Loader{imageID: imageID, path: path}, nil
}

func (l *Loader) ImageID() string { return l.imageID }

func (l *Loader) Load(ctx context.Context, cli *client.Client) error {
	file, err := os.Open(l.path)
	if err != nil {
		return err
	}
	defer file.Close()
	response, err := cli.ImageLoad(ctx, file, client.ImageLoadWithQuiet(true))
	if err != nil {
		return err
	}
	defer response.Close()
	// Docker can report an error in the stream after accepting the upload.
	return jsonmessage.DisplayStream(response, io.Discard)
}
