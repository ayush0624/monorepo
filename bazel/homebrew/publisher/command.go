// Publish Bazel outputs to a local tap only when invoked with bazel run.
package publisher

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

const tap = "local/test"

// Command constructs the local tap installer using the supplied executables.
func Command(installer Installer) *cobra.Command {
	var only bool
	cmd := &cobra.Command{
		Use: "brew-install FORMULA NAME=PATH...", Args: cobra.MinimumNArgs(2), SilenceUsage: true,
	}
	cmd.Flags().BoolVar(&only, "publish-only", false, "Publish without installing")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return installer.install(args[0], args[1:], only)
	}
	return cmd
}

type Installer struct {
	BrewPath string
	GitPath  string
}

func (i Installer) brew(args ...string) *exec.Cmd {
	cmd := exec.Command(i.BrewPath, args...)
	cmd.Env = append(os.Environ(), "HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_INSTALL_CLEANUP=1")
	cmd.Stderr = os.Stderr
	return cmd
}

func (i Installer) install(name string, files []string, only bool) error {
	path, err := i.brew("--repo", tap).Output()
	if err != nil {
		return err
	}
	repo := strings.TrimSpace(string(path))
	if _, err := os.Stat(filepath.Join(repo, ".git")); os.IsNotExist(err) {
		// brew tap-new creates an initial commit. Keep this tap entirely local.
		if err := exec.Command(i.GitPath, "init", "--quiet", repo).Run(); err != nil {
			return fmt.Errorf("initialize %s: %w", repo, err)
		}
	}
	if err := publish(repo, name, files); err != nil {
		return err
	}
	ref := tap + "/" + name
	if only {
		fmt.Println("Published", ref)
		return nil
	}
	// Homebrew upgrades an outdated installed formula on install.
	cmd := i.brew("install", ref)
	cmd.Stdout = os.Stdout
	return cmd.Run()
}
