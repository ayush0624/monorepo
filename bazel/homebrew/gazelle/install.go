package gazelle

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/ayush0624/monorepo/bazel/homebrew/gazelle/internal/directives"
	"github.com/bazelbuild/bazel-gazelle/label"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

func installer(settings directives.Settings, generated []*rule.Rule) (*rule.Rule, error) {
	runfiles := make([]string, 0, len(settings.Runfiles))
	for _, file := range settings.Runfiles {
		runfiles = append(runfiles, file.String())
	}

	var binary *rule.Rule
	for _, target := range generated {
		switch target.Kind() {
		case "go_test":
			addData(target, runfiles)
		case "go_binary":
			if settings.Install != nil && target.Name() == settings.Install.Binary {
				binary = target
			}
		}
	}
	if settings.Install == nil {
		return nil, nil
	}
	if binary == nil {
		return nil, fmt.Errorf("gazelle:brew install refers to missing go_binary %q", settings.Install.Binary)
	}
	addData(binary, runfiles)
	return installRule(*settings.Install, settings.Runfiles), nil
}

func installRule(install directives.Installation, runfiles []label.Label) *rule.Rule {
	target := rule.NewRule("brew_install", "install")
	target.SetAttr("binary", ":"+install.Binary)
	target.SetAttr("formula", install.Formula)
	if len(runfiles) > 0 {
		files := make(map[string]string, len(runfiles))
		for _, file := range runfiles {
			files[path.Join(file.Repo, file.Pkg, file.Name)] = file.String()
		}
		target.SetAttr("runfiles", files)
	}
	return target
}

func addGoData(filesByTarget map[string][]string, targets []*rule.Rule) {
	for _, target := range targets {
		if strings.HasPrefix(target.Kind(), "go_") {
			addData(target, filesByTarget[target.Name()])
		}
	}
}

func addData(target *rule.Rule, files []string) {
	if len(files) == 0 {
		return
	}
	data := target.AttrStrings("data")
	for _, file := range files {
		if !slices.Contains(data, file) {
			data = append(data, file)
		}
	}
	target.SetAttr("data", data)
}
