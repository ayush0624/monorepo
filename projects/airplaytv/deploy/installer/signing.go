package installer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ayush0624/monorepo/common/go/runfiles"
)

// DebugSigning preserves the local identity used before the rules_android
// migration. The private key never enters the Bazel action graph or remote cache.
type DebugSigning struct {
	Tool string
	Key  string
}

func (s DebugSigning) prepare(ctx context.Context, apk, dir string) (string, error) {
	if _, err := os.Stat(s.Key); errors.Is(err, os.ErrNotExist) {
		return apk, nil // Fresh installs use the rules_android debug signature.
	} else if err != nil {
		return "", err
	}
	signed := filepath.Join(dir, "local.apk")
	cmd, err := runfiles.BinaryContext(ctx, s.Tool, "sign", "--ks", s.Key, "--ks-pass", "pass:android", "--out", signed, apk)
	if err != nil {
		return "", err
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("signing local update: %w: %s", err, output)
	}
	return signed, nil
}

func (s DebugSigning) verify(ctx context.Context, apk string) ([]byte, error) {
	cmd, err := runfiles.BinaryContext(ctx, s.Tool, "verify", "--print-certs", apk)
	if err != nil {
		return nil, err
	}
	return cmd.CombinedOutput()
}
