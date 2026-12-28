// Package repository runs Git and the pinned git-spice in a single worktree.
package repository

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type BinaryFactory func(path string, args ...string) (*exec.Cmd, error)

type Client struct {
	dir    string
	binary BinaryFactory
}

func New(dir string, binary BinaryFactory) *Client {
	return &Client{dir: dir, binary: binary}
}

// Git captures stdout for queries while keeping Git diagnostics visible.
func (c *Client) Git(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = c.dir
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

func (c *Client) CurrentBranch() (string, error) {
	return c.Git("branch", "--show-current")
}

func (c *Client) spiceCommand(args ...string) (*exec.Cmd, error) {
	cmd, err := c.binary("git_spice/git-spice", args...)
	if err != nil {
		return nil, fmt.Errorf("locate git-spice: %w", err)
	}
	return cmd, nil
}

func (c *Client) Spice(args ...string) error {
	cmd, err := c.spiceCommand(args...)
	if err != nil {
		return err
	}
	return c.run(cmd)
}

func (c *Client) run(cmd *exec.Cmd) error {
	cmd.Dir = c.dir
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// AddWorktree resolves git-spice before creating a branch or directory.
func (c *Client) AddWorktree(dir, branch, base string) error {
	track, err := c.spiceCommand("-C", dir, "branch", "track", "--base", base)
	if err != nil {
		return err
	}
	if err := c.run(exec.Command("git", "worktree", "add", "-b", branch, "--", dir, base)); err != nil {
		return err
	}
	if err := c.run(track); err != nil {
		return fmt.Errorf("created %s but failed to track %s: %w", dir, branch, err)
	}
	return nil
}

func (c *Client) Initialized() bool {
	cmd := exec.Command("git", "show-ref", "--verify", "--quiet", "refs/spice/data")
	cmd.Dir = c.dir
	return cmd.Run() == nil
}
