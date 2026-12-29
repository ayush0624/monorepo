package gazelle

import (
	"path"
	"slices"
	"strings"

	"github.com/ayush0624/monorepo/bazel/swift/gazelle/project"
	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

const macOS = "@platforms//os:macos"

func libraryRule(module project.Module) *rule.Rule {
	lib := rule.NewRule("swift_library", module.Name)
	lib.SetAttr("module_name", module.Name)
	lib.SetAttr("visibility", []string{"//visibility:public"})
	setSources(lib, module)
	return lib
}

func testRule(module project.Module) *rule.Rule {
	test := rule.NewRule("swift_test", module.Name)
	setSources(test, module)
	return test
}

func setSources(target *rule.Rule, module project.Module) {
	target.SetAttr("srcs", module.Sources)
	if slices.Contains(module.Imports, "SwiftUI") {
		target.SetAttr("target_compatible_with", []string{macOS})
	}
}

// Limit deletion to targets following this extension's naming conventions.
func managedRule(pkg string, target *rule.Rule) bool {
	switch target.Kind() {
	case "swift_library":
		return target.Name() == path.Base(pkg)
	case "swift_test":
		return strings.HasSuffix(target.Name(), "Tests")
	case "macos_application":
		return slices.Contains(target.AttrStrings("infoplists"), plistLabel(pkg))
	}
	return false
}

func removedRules(args language.GenerateArgs, generated []*rule.Rule) []*rule.Rule {
	if args.File == nil {
		return nil
	}
	names := make(map[string]bool, len(generated))
	for _, target := range generated {
		names[target.Name()] = true
	}
	var removed []*rule.Rule
	for _, old := range args.File.Rules {
		if !names[old.Name()] && managedRule(args.Rel, old) {
			removed = append(removed, rule.NewRule(old.Kind(), old.Name()))
		}
	}
	return removed
}
