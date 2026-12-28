// Package runfiles locates data packaged with Bazel-built executables.
package runfiles

import (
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
	// Homebrew links executables into bin but keeps their runfiles in the keg.
	resolved, err := filepath.EvalSymlinks(program)
	if err != nil {
		return "", err
	}
	files, err := bazel.New(bazel.ProgramName(resolved))
	if err != nil {
		return "", err
	}
	path, err := files.Rlocation(name)
	if err != nil {
		return "", err
	}
	// Directory-backed runfiles can return a path even for missing entries.
	if _, err := os.Stat(path); err != nil {
		return "", err
	}
	return filepath.Abs(path)
}

// Binary prepares a command for a packaged executable without searching PATH.
func Binary(path string, args ...string) (*exec.Cmd, error) {
	absolute, err := Path(path)
	if err != nil {
		return nil, err
	}
	if _, err := exec.LookPath(absolute); err != nil {
		return nil, err
	}
	return exec.Command(absolute, args...), nil
}
