package gazelle

import (
	"path"

	"github.com/ayush0624/monorepo/bazel/swift/gazelle/internal/project"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

func plistLabel(pkg string) string {
	return "//" + path.Join(pkg, "resources") + ":Info.plist"
}

func applicationRule(pkg string, app *project.Application) *rule.Rule {
	target := rule.NewRule("macos_application", app.Bundle.Name)
	target.SetAttr("bundle_id", app.Bundle.Identifier)
	target.SetAttr("minimum_os_version", app.Bundle.MinimumOS)
	target.SetAttr("infoplists", []string{plistLabel(pkg)})
	target.SetAttr("deps", []string{"//" + path.Join(pkg, "app", app.MainModule)})
	target.SetAttr("target_compatible_with", []string{macOS})
	// Apple rules transition before checking compatibility. Filter bundles
	// before toolchain resolution in native Linux CI.
	target.SetAttr("tags", []string{"macos-bundle"})
	return target
}
