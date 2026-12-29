package docker

import (
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/stretchr/testify/require"
)

func TestRejectsDifferentOwner(t *testing.T) {
	info := container.InspectResponse{Image: "example", Config: &container.Config{Labels: map[string]string{"owner": "development"}}}
	require.ErrorContains(t, validateOwner(&info, "example", map[string]string{"owner": "tests"}), "owner")
}

func TestRejectsDifferentImage(t *testing.T) {
	labels := map[string]string{"owner": "tests"}
	info := container.InspectResponse{Image: "previous", Config: &container.Config{Labels: labels}}
	require.ErrorContains(t, validateOwner(&info, "current", labels), "image")
}
