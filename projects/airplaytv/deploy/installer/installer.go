// Package installer deploys a signed receiver APK to a single Fire OS device.
package installer

import (
	"context"
	"fmt"
	"io"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type Installer struct {
	adb, apk, component string
	signing             DebugSigning
}

func New(adb, apk, component string, signing DebugSigning) *Installer {
	return &Installer{adb: adb, apk: apk, component: component, signing: signing}
}

func (i *Installer) Cobra() *cobra.Command {
	var ip string
	var check bool
	cmd := &cobra.Command{
		Use:          "deploy (--ip ADDRESS | --check)",
		Short:        "Install and launch AirPlayTV on a Fire OS device",
		SilenceUsage: true,
		Args:         cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if check {
				return nil
			}
			if addr, err := netip.ParseAddr(ip); err != nil || !addr.Is4() {
				return fmt.Errorf("--ip must be a Fire TV IPv4 address")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return i.install(cmd.Context(), cmd.OutOrStdout(), ip+":5555", check)
		},
	}
	cmd.Flags().StringVar(&ip, "ip", "", "Fire TV IPv4 address")
	cmd.Flags().BoolVar(&check, "check", false, "Sign and verify locally without contacting a TV")
	cmd.MarkFlagsMutuallyExclusive("ip", "check")
	return cmd
}

func (i *Installer) run(ctx context.Context, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	data, err := exec.CommandContext(ctx, i.adb, args...).CombinedOutput()
	out := strings.TrimSpace(string(data))
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		return "", fmt.Errorf("adb %s: %w: %s", strings.Join(args, " "), err, out)
	}
	return out, nil
}

func (i *Installer) install(ctx context.Context, log io.Writer, serial string, check bool) error {
	abis, err := nativeABIs(i.apk)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "deploy-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	apk, err := i.signing.prepare(ctx, i.apk, dir)
	if err != nil {
		return err
	}
	if check {
		output, err := i.signing.verify(ctx, apk)
		fmt.Fprint(log, string(output))
		return err
	}
	fmt.Fprintf(log, "Connecting to %s. Approve debugging on the TV if prompted.\n", serial)
	connected, err := i.run(ctx, 15*time.Second, "connect", serial)
	if err != nil {
		return err
	}
	fmt.Fprintln(log, connected)
	if _, err := i.run(ctx, 45*time.Second, "-s", serial, "wait-for-device"); err != nil {
		return err
	}
	sdk, err := i.run(ctx, 15*time.Second, "-s", serial, "shell", "getprop", "ro.build.version.sdk")
	if err != nil {
		return err
	}
	api, err := strconv.Atoi(sdk)
	if err != nil {
		return fmt.Errorf("reading Android API level: %w", err)
	}
	deviceABIs, err := i.run(ctx, 15*time.Second, "-s", serial, "shell", "getprop", "ro.product.cpu.abilist")
	if err != nil {
		return err
	}
	if err := checkCompatibility(api, deviceABIs, abis); err != nil {
		return err
	}
	fmt.Fprintf(log, "Installing %s on %s (API %d, %s)\n", filepath.Base(apk), serial, api, deviceABIs)
	installed, err := i.run(ctx, 3*time.Minute, "-s", serial, "install", "-r", apk)
	if err != nil {
		return err
	}
	if !strings.Contains(installed, "Success") {
		return fmt.Errorf("installation failed: %s", installed)
	}
	launched, err := i.run(ctx, 15*time.Second, "-s", serial, "shell", "am", "start", "-W", "-n", i.component)
	if err != nil {
		return err
	}
	if !strings.Contains(launched, "Status: ok") {
		return fmt.Errorf("launch failed: %s", launched)
	}
	fmt.Fprintln(log, launched)
	return nil
}
