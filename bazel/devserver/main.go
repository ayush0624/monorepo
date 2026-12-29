package main

import (
	"os"

	"github.com/ayush0624/monorepo/bazel/devserver/command"
)

func main() {
	cmd := command.New(os.Getenv("BUILD_WORKSPACE_DIRECTORY"))
	if err := cmd.Cobra().Execute(); err != nil {
		os.Exit(1)
	}
}
