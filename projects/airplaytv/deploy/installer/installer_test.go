package installer

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/suite"
)

type InstallerSuite struct {
	suite.Suite
	command *cobra.Command
}

func TestInstaller(t *testing.T) {
	suite.Run(t, new(InstallerSuite))
}

func (s *InstallerSuite) SetupTest() {
	s.command = New("adb", s.apk("lib/arm64-v8a/test.so"), "example/.Main", DebugSigning{}).Cobra()
	s.command.SetErr(io.Discard)
}

func (s *InstallerSuite) apk(files ...string) string {
	s.T().Helper()
	path := filepath.Join(s.T().TempDir(), "test build.apk")
	file, err := os.Create(path)
	s.Require().NoError(err)
	writer := zip.NewWriter(file)
	for _, name := range files {
		_, err := writer.Create(name)
		s.Require().NoError(err)
	}
	s.Require().NoError(writer.Close())
	s.Require().NoError(file.Close())
	return path
}

func (s *InstallerSuite) TestAcceptsFireOS6With32BitABI() {
	path := s.apk("AndroidManifest.xml", "lib/armeabi-v7a/one.so", "lib/armeabi-v7a/two.so", "lib/arm64-v8a/one.so", "assets/x86/test.so")
	abis, err := nativeABIs(path)
	s.Require().NoError(err)
	s.ElementsMatch([]string{"armeabi-v7a", "arm64-v8a"}, abis)
	s.NoError(checkCompatibility(25, "armeabi-v7a,armeabi", abis))
}

func (s *InstallerSuite) TestRejects64BitOnlyAPKOn32BitTV() {
	s.ErrorContains(checkCompatibility(25, "armeabi-v7a,armeabi", []string{"arm64-v8a"}), "arm64-v8a")
}

func (s *InstallerSuite) TestRejectsOldOS() {
	s.ErrorContains(checkCompatibility(22, "armeabi-v7a", []string{"armeabi-v7a"}), "minimum 25")
}

func (s *InstallerSuite) TestRejectsAPKOverride() {
	s.command.SetArgs([]string{"--ip", "192.168.1.42", "--apk", "receiver.apk"})
	s.ErrorContains(s.command.Execute(), "unknown flag: --apk")
}

func (s *InstallerSuite) TestRequiresIPv4() {
	s.command.SetArgs([]string{"--ip", "localhost"})
	s.ErrorContains(s.command.Execute(), "IPv4")
}

func (s *InstallerSuite) TestRejectsArchiveWithoutManifestBeforeConnecting() {
	s.command.SetArgs([]string{"--ip", "192.168.1.42"})
	s.ErrorContains(s.command.Execute(), "manifest")
}

func (s *InstallerSuite) TestJavaOnlyAPKDoesNotRequireNativeLibraries() {
	abis, err := nativeABIs(s.apk("AndroidManifest.xml", "classes.dex"))
	s.Require().NoError(err)
	s.Empty(abis)
	s.NoError(checkCompatibility(25, "armeabi-v7a", abis))
}

func (s *InstallerSuite) TestFreshInstallKeepsBazelSignature() {
	dir := s.T().TempDir()
	apk := s.apk("AndroidManifest.xml", "classes.dex")
	signing := DebugSigning{Key: filepath.Join(dir, "absent.p12")}
	got, err := signing.prepare(s.T().Context(), apk, dir)
	s.Require().NoError(err)
	s.Equal(apk, got)
}
