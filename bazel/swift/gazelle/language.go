// Package gazelle generates Swift libraries, tests and macOS applications.
package gazelle

import (
	"log"
	"os"
	"path"
	"slices"

	"github.com/ayush0624/monorepo/bazel/swift/gazelle/internal/project"
	"github.com/bazelbuild/bazel-gazelle/config"
	"github.com/bazelbuild/bazel-gazelle/label"
	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/repo"
	"github.com/bazelbuild/bazel-gazelle/resolve"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

type extension struct{ language.BaseLang }

func NewLanguage() language.Language { return &extension{} }
func (*extension) Name() string      { return "swift" }

func (*extension) Loads() []rule.LoadInfo {
	return []rule.LoadInfo{
		{Name: "@build_bazel_rules_swift//swift:swift.bzl", Symbols: []string{"swift_library", "swift_test"}},
		{Name: "@build_bazel_rules_apple//apple:macos.bzl", Symbols: []string{"macos_application"}},
	}
}

func (*extension) Kinds() map[string]rule.KindInfo {
	// Gazelle cannot merge an arbitrary select. Supply XCTest linkopts on
	// creation and preserve the existing select on subsequent runs.
	swift := rule.KindInfo{
		NonEmptyAttrs:  map[string]bool{"srcs": true},
		MergeableAttrs: map[string]bool{"srcs": true, "module_name": true, "target_compatible_with": true},
		ResolveAttrs:   map[string]bool{"deps": true},
	}
	app := rule.KindInfo{
		NonEmptyAttrs: map[string]bool{"infoplists": true},
		MergeableAttrs: map[string]bool{
			"infoplists":             true,
			"bundle_id":              true,
			"minimum_os_version":     true,
			"deps":                   true,
			"target_compatible_with": true,
			"tags":                   true,
		},
	}
	return map[string]rule.KindInfo{
		"swift_library":     swift,
		"swift_test":        swift,
		"macos_application": app,
	}
}

func (*extension) GenerateRules(args language.GenerateArgs) language.GenerateResult {
	dir := os.DirFS(args.Dir)
	pkg, err := project.ReadPackage(dir, path.Base(args.Rel), args.RegularFiles)
	if err != nil {
		log.Fatalf("%s: %v", args.Rel, err)
	}

	var result language.GenerateResult
	if len(pkg.Library.Sources) > 0 {
		result.Gen = append(result.Gen, libraryRule(pkg.Library))
		result.Imports = append(result.Imports, pkg.Library.Dependencies())
	}
	for _, test := range pkg.Tests {
		result.Gen = append(result.Gen, testRule(test))
		result.Imports = append(result.Imports, test.Dependencies())
	}
	if slices.Contains(args.Subdirs, "resources") && slices.Contains(args.Subdirs, "app") {
		app, err := project.ReadApplication(dir)
		if err != nil {
			log.Fatalf("%s: %v", args.Rel, err)
		}
		if app != nil {
			result.Gen = append(result.Gen, applicationRule(args.Rel, app))
			result.Imports = append(result.Imports, nil)
		}
	}
	result.Empty = removedRules(args, result.Gen)
	return result
}

func (e *extension) Imports(_ *config.Config, r *rule.Rule, _ *rule.File) []resolve.ImportSpec {
	if r.Kind() != "swift_library" {
		return nil
	}
	return []resolve.ImportSpec{{Lang: e.Name(), Imp: r.AttrString("module_name")}}
}

func (e *extension) Resolve(
	c *config.Config,
	index *resolve.RuleIndex,
	_ *repo.RemoteCache,
	target *rule.Rule,
	imports any,
	from label.Label,
) {
	if target.Kind() == "macos_application" {
		return
	}
	var deps []string
	for _, module := range imports.([]string) {
		matches := index.FindRulesByImportWithConfig(c, resolve.ImportSpec{Lang: e.Name(), Imp: module}, e.Name())
		switch len(matches) {
		case 0: // SDK modules have no Bazel dependency.
		case 1:
			if !matches[0].IsSelfImport(from) {
				deps = append(deps, matches[0].Label.Rel(from.Repo, from.Pkg).String())
			}
		default:
			log.Fatalf("%s: ambiguous Swift module %q: %v", from, module, matches)
		}
	}
	target.DelAttr("deps")
	if len(deps) > 0 {
		slices.Sort(deps)
		target.SetAttr("deps", deps)
	}
}
