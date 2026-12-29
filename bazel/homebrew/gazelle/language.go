// Package gazelle generates local Homebrew installers for Go commands.
package gazelle

import (
	"log"

	"github.com/ayush0624/monorepo/bazel/homebrew/gazelle/internal/directives"
	"github.com/bazelbuild/bazel-gazelle/config"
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

func (e *extension) Configure(c *config.Config, rel string, f *rule.File) {
	parent, _ := c.Exts[e.Name()].(directives.Settings)
	var entries []rule.Directive
	if f != nil {
		entries = f.Directives
	}
	settings, err := directives.Parse(parent, entries)
	if err != nil {
		log.Fatalf("//%s: %v", rel, err)
	}
	c.Exts[e.Name()] = settings
}

func (e *extension) GenerateRules(args language.GenerateArgs) language.GenerateResult {
	settings := args.Config.Exts[e.Name()].(directives.Settings)
	// Gazelle preserves existing Go data on merge. Update both copies.
	if args.File != nil {
		addGoData(settings.GoData, args.File.Rules)
	}
	addGoData(settings.GoData, args.OtherGen)

	install, err := installer(settings, args.OtherGen)
	if err != nil {
		log.Fatalf("//%s: %v", args.Rel, err)
	}
	if install == nil {
		return language.GenerateResult{Empty: []*rule.Rule{rule.NewRule("brew_install", "install")}}
	}
	return language.GenerateResult{Gen: []*rule.Rule{install}, Imports: []interface{}{nil}}
}
