package main

import (
	"os"

	"github.com/ayush0624/monorepo/bazel/homebrew/install"
	"github.com/ayush0624/monorepo/bazel/homebrew/tap"
)

func main() {
	cmd := install.New(tap.New("local/test"))
	if err := cmd.Cobra().Execute(); err != nil {
		os.Exit(1)
	}
}
