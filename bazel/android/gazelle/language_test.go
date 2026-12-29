package gazelle

import (
	"testing"

	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/rule"
	"github.com/stretchr/testify/suite"
)

type APKSuite struct {
	suite.Suite
	plugin language.Language
}

func TestAPK(t *testing.T) { suite.Run(t, new(APKSuite)) }

func (s *APKSuite) SetupTest() { s.plugin = Wrap(&language.BaseLang{}) }

func (s *APKSuite) load(content string) *rule.File {
	s.T().Helper()
	file, err := rule.LoadData("BUILD.bazel", "tv", []byte(content))
	s.Require().NoError(err)
	return file
}

func (s *APKSuite) TestGeneratesPackage() {
	file := s.load("# gazelle:android_apk receiver com.example.tv Manifest.xml MainActivity.java Playback.java\n")
	result := s.plugin.GenerateRules(language.GenerateArgs{File: file})
	s.Require().Len(result.Gen, 1)
	s.Len(result.Imports, 1)
	target := result.Gen[0]
	s.Equal("android_apk", target.Kind())
	s.Equal("receiver", target.Name())
	s.Equal("com.example.tv", target.AttrString("custom_package"))
	s.Equal("Manifest.xml", target.AttrString("manifest"))
	s.Equal([]string{"MainActivity.java", "Playback.java"}, target.AttrStrings("srcs"))
	s.Equal([]string{"//visibility:public"}, target.AttrStrings("visibility"))
}

func (s *APKSuite) TestRemovedDirectiveCleansOnlyAPK() {
	file := s.load(`android_apk(name="old", manifest="Manifest.xml", srcs=["Activity.java"])
filegroup(name="assets")`)
	result := s.plugin.GenerateRules(language.GenerateArgs{File: file})
	s.Require().Len(result.Empty, 1)
	s.Equal("old", result.Empty[0].Name())
}

func (s *APKSuite) TestRequiresSource() {
	file := s.load("# gazelle:android_apk receiver com.example.tv Manifest.xml\n")
	s.ErrorContains(generateAPKs(file, &language.GenerateResult{}), "NAME CUSTOM_PACKAGE MANIFEST SOURCE")
}

func (s *APKSuite) TestRequiresPackageEvenWithMultipleSources() {
	file := s.load("# gazelle:android_apk receiver Manifest.xml MainActivity.java Playback.java\n")
	s.ErrorContains(generateAPKs(file, &language.GenerateResult{}), "XML manifest")
}

func (s *APKSuite) TestRejectsInvalidPackage() {
	file := s.load("# gazelle:android_apk receiver com..example Manifest.xml MainActivity.java\n")
	s.ErrorContains(generateAPKs(file, &language.GenerateResult{}), "invalid Android package")
}

func (s *APKSuite) TestRejectsDuplicateTargets() {
	file := s.load("# gazelle:android_apk receiver com.example.tv Manifest.xml First.java\n# gazelle:android_apk receiver com.example.tv Manifest.xml Second.java\n")
	s.ErrorContains(generateAPKs(file, &language.GenerateResult{}), "duplicate")
}

func (s *APKSuite) TestSeparatesPrebuiltLibrariesFromSources() {
	file := s.load("# gazelle:android_apk demo com.example.demo Manifest.xml Main.java jni=@external//:libs jni=:more\n")
	result := s.plugin.GenerateRules(language.GenerateArgs{File: file})
	s.Require().Len(result.Gen, 1)
	s.Equal([]string{"Main.java"}, result.Gen[0].AttrStrings("srcs"))
	s.Equal([]string{"@external//:libs", ":more"}, result.Gen[0].AttrStrings("jni"))
}

func (s *APKSuite) TestNativeLibrariesStillRequireSource() {
	file := s.load("# gazelle:android_apk demo com.example.demo Manifest.xml jni=:libs\n")
	s.ErrorContains(generateAPKs(file, &language.GenerateResult{}), "Java source")
}
