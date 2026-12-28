// Package tap manages a machine-local Homebrew repository.
package tap

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Local struct {
	name string
}

func New(name string) *Local {
	return &Local{name: name}
}

func (t *Local) Reference(formula string) string {
	return t.name + "/" + formula
}

// Initialize leaves the tap local and uncommitted. brew tap-new creates a commit.
func (t *Local) Initialize(ctx context.Context) (string, error) {
	output, err := brew(ctx, "--repo", t.name).Output()
	if err != nil {
		return "", fmt.Errorf("locate tap %s: %w", t.name, err)
	}
	dir := strings.TrimSpace(string(output))
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("invalid tap directory %q", dir)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		return dir, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	cmd := exec.CommandContext(ctx, "git", "init", "--quiet", dir)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("initialize %s: %w", dir, err)
	}
	return dir, nil
}

// Install upgrades an existing formula if the local tap has a newer version.
func (t *Local) Install(ctx context.Context, name string, out io.Writer) error {
	cmd := brew(ctx, "install", t.Reference(name))
	cmd.Stdout = out
	return cmd.Run()
}

func brew(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "brew", args...)
	cmd.Env = append(os.Environ(), "HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_INSTALL_CLEANUP=1")
	cmd.Stderr = os.Stderr
	return cmd
}
