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
	s.ErrorContains(generateAndroidRules(file, &language.GenerateResult{}), "Java source")
}

func (s *APKSuite) TestRequiresPackageEvenWithMultipleSources() {
	file := s.load("# gazelle:android_apk receiver Manifest.xml MainActivity.java Playback.java\n")
	s.ErrorContains(generateAndroidRules(file, &language.GenerateResult{}), "XML manifest")
}

func (s *APKSuite) TestRejectsInvalidPackage() {
	file := s.load("# gazelle:android_apk receiver com..example Manifest.xml MainActivity.java\n")
	s.ErrorContains(generateAndroidRules(file, &language.GenerateResult{}), "invalid Android package")
}

func (s *APKSuite) TestRejectsDuplicateTargets() {
	file := s.load("# gazelle:android_apk receiver com.example.tv Manifest.xml First.java\n# gazelle:android_apk receiver com.example.tv Manifest.xml Second.java\n")
	s.ErrorContains(generateAndroidRules(file, &language.GenerateResult{}), "duplicate")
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
	s.ErrorContains(generateAndroidRules(file, &language.GenerateResult{}), "Java source")
}

func (s *APKSuite) TestHostTestUsesJavaMainWithoutAndroidSDK() {
	file := s.load("# gazelle:android_jvm_test playback com.example.PlaybackTest PlaybackTest.java Playback.java\n")
	result := s.plugin.GenerateRules(language.GenerateArgs{File: file})
	s.Require().Len(result.Gen, 1)
	target := result.Gen[0]
	s.Equal("java_test", target.Kind())
	s.Equal("playback", target.Name())
	s.Equal("com.example.PlaybackTest", target.AttrString("main_class"))
	s.Equal(rule.ExprFromValue(false), target.Attr("use_testrunner"))
	s.Equal([]string{"PlaybackTest.java", "Playback.java"}, target.AttrStrings("srcs"))
	s.Equal([]string{"android-host"}, target.AttrStrings("tags"))
}

func (s *APKSuite) TestRemovedDirectivesPreserveUnownedTests() {
	file := s.load(`java_test(name="old",tags=["android-host"],srcs=["Old.java"])
java_test(name="other",srcs=["Other.java"])
test_suite(name="other_suite",tests=[":other"])`)
	result := s.plugin.GenerateRules(language.GenerateArgs{File: file})
	s.Require().Len(result.Empty, 1)
	s.Equal("old", result.Empty[0].Name())
}

func (s *APKSuite) TestRejectsTestNameCollidingWithAPK() {
	file := s.load("# gazelle:android_apk demo com.example.tv Manifest.xml Main.java\n# gazelle:android_jvm_test demo com.example.Test Test.java\n")
	s.ErrorContains(generateAndroidRules(file, &language.GenerateResult{}), "duplicate")
}

func (s *APKSuite) TestRejectsMissingTestSource() {
	file := s.load("# gazelle:android_jvm_test playback com.example.PlaybackTest\n")
	s.ErrorContains(generateAndroidRules(file, &language.GenerateResult{}), "MAIN_CLASS SOURCE")
}

func (s *APKSuite) TestCombinesSplitAPKInputsInDeclarationOrder() {
	file := s.load(`# gazelle:android_srcs tv Main.java Playback.java
# gazelle:android_apk tv com.example.tv Manifest.xml
# gazelle:android_jni tv @engine//:receiver
# gazelle:android_srcs tv Controls.java
# gazelle:android_jni tv @audio//:bridge :extra
`)
	result := s.plugin.GenerateRules(language.GenerateArgs{File: file})
	s.Require().Len(result.Gen, 1)
	s.Equal([]string{"Main.java", "Playback.java", "Controls.java"}, result.Gen[0].AttrStrings("srcs"))
	s.Equal([]string{"@engine//:receiver", "@audio//:bridge", ":extra"}, result.Gen[0].AttrStrings("jni"))
}

func (s *APKSuite) TestAppendsSplitInputsToInlineInputs() {
	file := s.load(`# gazelle:android_apk tv com.example.tv Manifest.xml Main.java jni=:first
# gazelle:android_srcs tv Playback.java
# gazelle:android_jni tv :second
`)
	result := s.plugin.GenerateRules(language.GenerateArgs{File: file})
	s.Require().Len(result.Gen, 1)
	s.Equal([]string{"Main.java", "Playback.java"}, result.Gen[0].AttrStrings("srcs"))
	s.Equal([]string{":first", ":second"}, result.Gen[0].AttrStrings("jni"))
}

func (s *APKSuite) TestRejectsUnknownSourceOwner() {
	file := s.load("# gazelle:android_srcs missing Main.java\n")
	s.ErrorContains(generateAndroidRules(file, &language.GenerateResult{}), "unknown android_apk")
}

func (s *APKSuite) TestRejectsNativeLibrariesOnHostTest() {
	file := s.load("# gazelle:android_jvm_test host com.example.Test Test.java\n# gazelle:android_jni host :libs\n")
	s.ErrorContains(generateAndroidRules(file, &language.GenerateResult{}), "unknown android_apk")
}

func (s *APKSuite) TestRejectsEmptyInputGroup() {
	file := s.load("# gazelle:android_srcs tv\n")
	s.ErrorContains(generateAndroidRules(file, &language.GenerateResult{}), "expected NAME LABEL")
}
