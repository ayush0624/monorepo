package main

import (
	"fmt"
	"os"

	"github.com/ayush0624/monorepo/common/go/runfiles"
	"github.com/ayush0624/monorepo/projects/airplaytv/deploy/installer"
)

func main() {
	adb, err := runfiles.Path("android_host_sdk/tools/sdk/platform-tools/adb")
	if err != nil {
		fmt.Fprintln(os.Stderr, "locating adb:", err)
		os.Exit(1)
	}
	apk, err := runfiles.Path("monorepo/projects/airplaytv/fireos/receiver.apk")
	if err != nil {
		fmt.Fprintln(os.Stderr, "locating receiver:", err)
		os.Exit(1)
	}
	receiver := installer.New(adb, apk, "com.ayush0624.airplaytv/.MainActivity")
	if err := receiver.Cobra().Execute(); err != nil {
		os.Exit(1)
	}
}
