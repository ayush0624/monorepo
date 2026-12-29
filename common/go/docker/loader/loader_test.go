package loader

import (
	"archive/tar"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImageIDFromManifestAfterLayer(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "*.tar")
	require.NoError(t, err)
	writer := tar.NewWriter(file)
	require.NoError(t, writer.WriteHeader(&tar.Header{Name: "layer.tar", Size: 5}))
	_, err = writer.Write([]byte("layer"))
	require.NoError(t, err)

	digest := strings.Repeat("a", 64)
	manifest := []byte(`[{"Config":"blobs/sha256/` + digest + `"}]`)
	require.NoError(t, writer.WriteHeader(&tar.Header{Name: "manifest.json", Size: int64(len(manifest))}))
	_, err = writer.Write(manifest)
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	require.NoError(t, file.Close())

	image, err := open(file.Name())
	require.NoError(t, err)
	require.Equal(t, "sha256:"+digest, image.ImageID())
}
