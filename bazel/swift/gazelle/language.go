// Package gazelle generates Swift libraries, tests and macOS applications.
package gazelle

import (
	"log"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/ayush0624/monorepo/bazel/swift/gazelle/project"
	"github.com/bazelbuild/bazel-gazelle/config"
	"github.com/bazelbuild/bazel-gazelle/label"
	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/repo"
	"github.com/bazelbuild/bazel-gazelle/resolve"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

type extension struct {
	language.BaseLang
	packages map[string][]string
}

func NewLanguage() language.Language {
	packages, err := packageImports()
	if err != nil {
		log.Fatalf("loading Swift dependencies: %v", err)
	}
	return &extension{packages: packages}
}

func (*extension) Name() string { return "swift" }

func (*extension) Loads() []rule.LoadInfo {
	return []rule.LoadInfo{
		{Name: "@build_bazel_rules_swift//swift:swift.bzl", Symbols: []string{"swift_library"}},
		{Name: "//bazel/swift:defs.bzl", Symbols: []string{"swift_test"}},
		{Name: "@build_bazel_rules_apple//apple:macos.bzl", Symbols: []string{"macos_application"}},
	}
}

func (*extension) Kinds() map[string]rule.KindInfo {
	swift := rule.KindInfo{
		NonEmptyAttrs:  map[string]bool{"srcs": true},
		MergeableAttrs: map[string]bool{"srcs": true, "module_name": true, "target_compatible_with": true},
		ResolveAttrs:   map[string]bool{"deps": true},
	}
	library := swift
	library.MergeableAttrs = maps.Clone(swift.MergeableAttrs)
	library.MergeableAttrs["testonly"] = true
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
		"swift_library":     library,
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
		lib := libraryRule(pkg.Library)
		if strings.HasSuffix(pkg.Library.Name, "Testing") {
			lib.SetAttr("testonly", true)
		}
		result.Gen = append(result.Gen, lib)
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
		imp := resolve.ImportSpec{Lang: e.Name(), Imp: module}
		if dep, ok := resolve.FindRuleWithOverride(c, imp, e.Name()); ok {
			if !dep.Equal(from) {
				deps = append(deps, dep.Rel(from.Repo, from.Pkg).String())
			}
			continue
		}
		matches := index.FindRulesByImportWithConfig(c, imp, e.Name())
		switch len(matches) {
		case 0:
			// SDK imports have no Bazel dependency.
			candidates := e.packages[module]
			if len(candidates) > 1 {
				log.Fatalf("%s: ambiguous Swift import %s: %v. Use gazelle:resolve swift to select a product", from, module, candidates)
			}
			deps = append(deps, candidates...)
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
		target.SetAttr("deps", slices.Compact(deps))
	}
}
