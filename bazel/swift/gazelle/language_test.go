package gazelle

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bazelbuild/bazel-gazelle/config"
	"github.com/bazelbuild/bazel-gazelle/label"
	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/resolve"
	"github.com/bazelbuild/bazel-gazelle/rule"
	"github.com/stretchr/testify/suite"
)

type GenerationSuite struct {
	suite.Suite
	plugin language.Language
	config *config.Config
	index  *resolve.RuleIndex
}

func TestGeneration(t *testing.T) { suite.Run(t, new(GenerationSuite)) }

func (s *GenerationSuite) SetupTest() {
	s.plugin = NewLanguage()
	s.config = config.New()
	new(resolve.Configurer).RegisterFlags(nil, "update", s.config)
	s.index = resolve.NewRuleIndex(func(*rule.Rule, string) resolve.Resolver { return s.plugin })
}

func (s *GenerationSuite) generate(pkg string, files map[string]string) language.GenerateResult {
	s.T().Helper()
	args := language.GenerateArgs{Dir: s.T().TempDir(), Rel: pkg, Config: s.config}
	for name, content := range files {
		if name == "BUILD.bazel" {
			file, err := rule.LoadData(name, pkg, []byte(content))
			s.Require().NoError(err)
			args.File = file
			new(resolve.Configurer).Configure(s.config, pkg, file)
			continue
		}
		s.Require().NoError(os.WriteFile(filepath.Join(args.Dir, name), []byte(content), 0600))
		args.RegularFiles = append(args.RegularFiles, name)
	}
	result := s.plugin.GenerateRules(args)
	s.Require().Len(result.Imports, len(result.Gen))
	for _, target := range result.Gen {
		s.index.AddRule(s.config, target, &rule.File{Pkg: pkg})
	}
	return result
}

func (s *GenerationSuite) TestLibraryCollectsOnlySwiftSources() {
	result := s.generate("app/Core", map[string]string{"Store.swift": "import Foundation", "Item.swift": "import Foundation", "README.md": "import SwiftUI"})
	s.Require().Len(result.Gen, 1)
	lib := result.Gen[0]
	s.Equal("swift_library", lib.Kind())
	s.Equal("Core", lib.Name())
	s.Equal("Core", lib.AttrString("module_name"))
	s.ElementsMatch([]string{"Store.swift", "Item.swift"}, lib.AttrStrings("srcs"))
	s.Nil(lib.Attr("target_compatible_with"))
}

func (s *GenerationSuite) TestSwiftUIRestrictsLibraryToMac() {
	result := s.generate("app/UI", map[string]string{"View.swift": "  import SwiftUI"})
	s.Require().Len(result.Gen, 1)
	s.Equal([]string{"@platforms//os:macos"}, result.Gen[0].AttrStrings("target_compatible_with"))
}

func (s *GenerationSuite) TestTestingSuffixMakesLibraryTestOnly() {
	result := s.generate("common/swift/PostgresTesting", map[string]string{"Database.swift": "import Foundation"})
	lib := result.Gen[0]
	s.Equal("PostgresTesting", lib.Name())
	s.True(lib.AttrBool("testonly"))
	s.True(managedRule("common/swift/PostgresTesting", lib))
}

func (s *GenerationSuite) TestXCTestUsesSharedMacro() {
	result := s.generate("tests", map[string]string{"ItemTests.swift": "import XCTest"})
	s.Require().Len(result.Gen, 1)
	s.Nil(result.Gen[0].Attr("linkopts"))
	s.Contains(s.plugin.Loads(), rule.LoadInfo{Name: "//bazel/swift:defs.bzl", Symbols: []string{"swift_test"}})
}

func (s *GenerationSuite) TestSwiftPackageManifestIsNotALibrary() {
	result := s.generate("app", map[string]string{"Package.swift": "import PackageDescription"})
	s.Empty(result.Gen)
}

func (s *GenerationSuite) TestAutomaticPackageAndRunfilesResolution() {
	result := s.generate("app/Store", map[string]string{"Store.swift": "import Foundation\nimport BazelRunfiles\nimport PostgresNIO"})
	lib := result.Gen[0]
	s.index.Finish()
	s.plugin.Resolve(s.config, s.index, nil, lib, result.Imports[0], label.New("", "app/Store", "Store"))
	s.ElementsMatch([]string{"@build_bazel_rules_swift//swift/runfiles", "@swiftpkg_postgres_nio//:PostgresNIO"}, lib.AttrStrings("deps"))
}

func (s *GenerationSuite) TestTestableImportResolvesLocalModule() {
	s.generate("app/Core", map[string]string{"Item.swift": "import Foundation"})
	result := s.generate("tests", map[string]string{"ItemTests.swift": "import XCTest\n@testable import Core\nimport struct Core.Item"})
	s.Require().Len(result.Gen, 1)
	test := result.Gen[0]
	s.Equal("swift_test", test.Kind())
	s.Equal("ItemTests", test.Name())
	s.index.Finish()
	s.plugin.Resolve(s.config, s.index, nil, test, result.Imports[0], label.New("", "tests", test.Name()))
	s.Equal([]string{"//app/Core"}, test.AttrStrings("deps"))
}

func (s *GenerationSuite) TestRemovedTestIsPruned() {
	f, err := rule.LoadData("BUILD.bazel", "tests", []byte("swift_test(name = \"OldTests\", srcs = [\"OldTests.swift\"])"))
	s.Require().NoError(err)
	result := s.plugin.GenerateRules(language.GenerateArgs{File: f, Rel: "tests", Config: s.config})
	s.Require().Len(result.Empty, 1)
	s.Equal("OldTests", result.Empty[0].Name())
}

func (s *GenerationSuite) TestResolveDirectiveOverridesLocalModule() {
	s.generate("app/BazelRunfiles", map[string]string{"Runfiles.swift": "import Foundation"})
	result := s.generate("common/Support", map[string]string{
		"BUILD.bazel":   "# gazelle:resolve swift BazelRunfiles @build_bazel_rules_swift//swift/runfiles\n",
		"Support.swift": "import BazelRunfiles\nimport Foundation",
	})
	s.index.Finish()
	lib := result.Gen[0]
	from := label.New("", "common/Support", lib.Name())
	s.plugin.Resolve(s.config, s.index, nil, lib, result.Imports[0], from)
	s.Equal([]string{"@build_bazel_rules_swift//swift/runfiles"}, lib.AttrStrings("deps"))
}
