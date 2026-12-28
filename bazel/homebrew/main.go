package main

import (
	"os"

	"github.com/ayush0624/monorepo/bazel/homebrew/publisher"
)

func main() {
	if publisher.Command(publisher.Installer{BrewPath: "brew", GitPath: "git"}).Execute() != nil {
		os.Exit(1)
	}
}
