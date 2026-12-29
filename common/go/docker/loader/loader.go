// Package loader imports packaged image archives into Docker.
package loader

import (
	"context"
	"io"
	"os"
	"strings"

	"github.com/moby/moby/client"
	"github.com/moby/moby/client/pkg/jsonmessage"
)

type Loader struct {
	imageID string
	path    string
}

// New reads the packaged image ID without opening the archive.
func New(archive, idFile string) (*Loader, error) {
	id, err := os.ReadFile(idFile)
	if err != nil {
		return nil, err
	}
	return &Loader{imageID: strings.TrimSpace(string(id)), path: archive}, nil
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
