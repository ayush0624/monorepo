// Package runfiles locates data packaged with Bazel-built executables.
package runfiles

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"

	bazel "github.com/bazelbuild/rules_go/go/runfiles"
)

// Path resolves an apparent repository name and path, such as "tools/bin/tool".
// The result is absolute so it can also be used from another working directory.
func Path(name string) (string, error) {
	program, err := os.Executable()
	if err != nil {
		return "", err
	}
	return lookup(program, name)
}

func lookup(program, name string) (string, error) {
	path, _, err := resolve(program, name)
	return path, err
}

func resolve(program, name string) (string, []string, error) {
	// Homebrew links executables into bin but keeps their runfiles in the keg.
	resolved, err := filepath.EvalSymlinks(program)
	if err != nil {
		return "", nil, err
	}
	files, err := bazel.New(bazel.ProgramName(resolved))
	if err != nil {
		return "", nil, err
	}
	path, err := files.Rlocation(name)
	if err != nil {
		return "", nil, err
	}
	// Directory-backed runfiles can return a path even for missing entries.
	if _, err := os.Stat(path); err != nil {
		return "", nil, err
	}
	absolute, err := filepath.Abs(path)
	return absolute, files.Env(), err
}

// Binary prepares a command for a packaged executable without searching PATH.
func Binary(path string, args ...string) (*exec.Cmd, error) {
	return BinaryContext(context.Background(), path, args...)
}

// BinaryContext forwards the same runfiles environment to child launchers.
func BinaryContext(ctx context.Context, path string, args ...string) (*exec.Cmd, error) {
	program, err := os.Executable()
	if err != nil {
		return nil, err
	}
	absolute, env, err := resolve(program, path)
	if err != nil {
		return nil, err
	}
	if _, err := exec.LookPath(absolute); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, absolute, args...)
	cmd.Env = append(cmd.Environ(), env...)
	return cmd, nil
}
