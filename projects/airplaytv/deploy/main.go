package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ayush0624/monorepo/common/go/runfiles"
	"github.com/ayush0624/monorepo/projects/airplaytv/deploy/installer"
)

func main() {
	adb, err := runfiles.Path("androidsdk/platform-tools/adb")
	if err != nil {
		fmt.Fprintln(os.Stderr, "locating adb:", err)
		os.Exit(1)
	}
	apk, err := runfiles.Path("monorepo/projects/airplaytv/fireos/receiver.apk")
	if err != nil {
		fmt.Fprintln(os.Stderr, "locating receiver:", err)
		os.Exit(1)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	signing := installer.DebugSigning{
		Tool: "androidsdk/apksigner",
		Key:  filepath.Join(home, ".android", "airplaytv-debug.p12"),
	}
	receiver := installer.New(adb, apk, "com.ayush0624.airplaytv/.MainActivity", signing)
	if err := receiver.Cobra().Execute(); err != nil {
		os.Exit(1)
	}
}
