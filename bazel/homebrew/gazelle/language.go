// Package gazelle generates local Homebrew installers for Go commands.
package gazelle

import (
	"fmt"
	"log"
	"path"
	"slices"
	"strings"

	"github.com/bazelbuild/bazel-gazelle/config"
	"github.com/bazelbuild/bazel-gazelle/label"
	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

type extension struct{ language.BaseLang }

func NewLanguage() language.Language         { return &extension{} }
func (*extension) Name() string              { return "homebrew" }
func (*extension) KnownDirectives() []string { return []string{"brew", "go_data"} }
func (*extension) Loads() []rule.LoadInfo {
	return []rule.LoadInfo{{Name: "//bazel/homebrew:defs.bzl", Symbols: []string{"brew_install"}}}
}
func (*extension) Kinds() map[string]rule.KindInfo {
	return map[string]rule.KindInfo{"brew_install": {
		NonEmptyAttrs:  map[string]bool{"binary": true},
		MergeableAttrs: map[string]bool{"binary": true, "formula": true, "runfiles": true},
	}}
}

type settings struct {
	binary, formula string
	files           []label.Label
}

func (s *settings) apply(value string) error {
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return fmt.Errorf("expected brew install or link_runfiles")
	}
	switch fields[0] {
	case "install":
		if s.binary != "" {
			return fmt.Errorf("only one brew install directive is supported per package")
		}
		if len(fields) != 4 || fields[2] != "as" {
			return fmt.Errorf("expected # gazelle:brew install :BINARY as FORMULA")
		}
		binary, local := strings.CutPrefix(fields[1], ":")
		if !local || binary == "" {
			return fmt.Errorf("expected a local target, got %q", fields[1])
		}
		s.binary, s.formula = binary, fields[3]
	case "link_runfiles":
		if len(fields) < 3 {
			return fmt.Errorf("expected # gazelle:brew link_runfiles :BINARY LABEL[, LABEL ...]")
		}
		if s.binary == "" || fields[1] != ":"+s.binary {
			return fmt.Errorf("no preceding brew install for %q", fields[1])
		}
		return s.linkRunfiles(strings.Join(fields[2:], " "))
	default:
		return fmt.Errorf("unknown brew directive %q", fields[0])
	}
	return nil
}

func (s *settings) linkRunfiles(list string) error {
	for _, item := range strings.Split(list, ",") {
		name := strings.TrimSpace(item)
		file, err := label.Parse(name)
		if err != nil || file.Repo == "" {
			return fmt.Errorf("expected an external runfile label, got %q", name)
		}
		s.files = append(s.files, file)
	}
	return nil
}

// Only runfiles propagate to tests in descendant packages.
func (e *extension) Configure(c *config.Config, rel string, f *rule.File) {
	parent, _ := c.Exts[e.Name()].(settings)
	cfg := settings{files: slices.Clone(parent.files)}
	if f != nil {
		for _, d := range f.Directives {
			if d.Key != "brew" {
				continue
			}
			if err := cfg.apply(d.Value); err != nil {
				log.Fatalf("%s: %v", rel, err)
			}
		}
	}
	c.Exts[e.Name()] = cfg
}

func (e *extension) GenerateRules(args language.GenerateArgs) language.GenerateResult {
	if args.File != nil {
		applyGoData(args.File, args.OtherGen)
	}
	cfg := args.Config.Exts[e.Name()].(settings)
	found := false
	for _, r := range args.OtherGen {
		if r.Kind() == "go_binary" && r.Name() == cfg.binary {
			found = true
		} else if r.Kind() != "go_test" {
			continue
		}
		cfg.addData(r)
	}
	if cfg.binary == "" {
		return language.GenerateResult{Empty: []*rule.Rule{rule.NewRule("brew_install", "install")}}
	}
	if !found {
		log.Fatalf("%s: gazelle:brew install refers to missing go_binary %q", args.Rel, cfg.binary)
	}
	install := rule.NewRule("brew_install", "install")
	install.SetAttr("binary", ":"+cfg.binary)
	install.SetAttr("formula", cfg.formula)
	if len(cfg.files) > 0 {
		files := map[string]string{}
		for _, file := range cfg.files {
			files[path.Join(file.Repo, file.Pkg, file.Name)] = file.String()
		}
		install.SetAttr("runfiles", files)
	}
	return language.GenerateResult{Gen: []*rule.Rule{install}, Imports: []interface{}{nil}}
}

func (s settings) addData(r *rule.Rule) {
	data := r.AttrStrings("data")
	for _, file := range s.files {
		if !slices.Contains(data, file.String()) {
			data = append(data, file.String())
		}
	}
	if len(s.files) > 0 {
		r.SetAttr("data", data)
	}
}

// Gazelle preserves existing Go data attributes during a merge. Update both
// the existing rule and its generated counterpart when adding a runfile.
func applyGoData(f *rule.File, generated []*rule.Rule) {
	for _, d := range f.Directives {
		if d.Key != "go_data" {
			continue
		}
		fields := strings.Fields(d.Value)
		if len(fields) < 2 || !strings.HasPrefix(fields[0], ":") {
			log.Fatalf("%s: expected # gazelle:go_data :TARGET FILE ...", f.Path)
		}
		for _, r := range slices.Concat(f.Rules, generated) {
			if ":"+r.Name() != fields[0] || !strings.HasPrefix(r.Kind(), "go_") {
				continue
			}
			data := r.AttrStrings("data")
			for _, file := range fields[1:] {
				if !slices.Contains(data, file) {
					data = append(data, file)
				}
			}
			r.SetAttr("data", data)
		}
	}
}
