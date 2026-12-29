// Package data merges runtime files into Gazelle rules.
package data

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

type wrapper struct{ language.Language }

// Wrap adds package-local gazelle:data support to an existing language.
func Wrap(plugin language.Language) language.Language {
	return &wrapper{Language: plugin}
}

func (w *wrapper) KnownDirectives() []string {
	return append(slices.Clip(w.Language.KnownDirectives()), "data")
}

func (w *wrapper) GenerateRules(args language.GenerateArgs) language.GenerateResult {
	result := w.Language.GenerateRules(args)
	if args.File == nil {
		return result
	}

	files := make(targets)
	for _, directive := range args.File.Directives {
		if directive.Key == "data" {
			if err := files.add(directive.Value); err != nil {
				log.Fatalf("//%s: gazelle:data: %v", args.Rel, err)
			}
		}
	}
	// Some languages preserve the existing attribute when merging generated rules.
	if len(files) > 0 {
		for _, rules := range [][]*rule.Rule{args.OtherGen, result.Gen, args.File.Rules} {
			if err := files.apply(rules); err != nil {
				log.Fatalf("//%s: gazelle:data: %v", args.Rel, err)
			}
		}
	}
	return result
}

type targets map[string][]string

func (t targets) add(value string) error {
	fields := strings.Fields(value)
	if len(fields) < 2 || !strings.HasPrefix(fields[0], ":") || fields[0] == ":" {
		return fmt.Errorf("expected :TARGET FILE ..., got %q", value)
	}
	name := fields[0][1:]
	for _, file := range fields[1:] {
		if !slices.Contains(t[name], file) {
			t[name] = append(t[name], file)
		}
	}
	return nil
}

func (t targets) apply(rules []*rule.Rule) error {
	for _, target := range rules {
		if err := Merge(target, t[target.Name()]); err != nil {
			return err
		}
	}
	return nil
}

// Merge preserves existing data, including conditional expressions and keep comments.
func Merge(target *rule.Rule, files []string) error {
	if len(files) == 0 {
		return nil
	}
	addition := rule.NewRule(target.Kind(), target.Name())
	addition.SetAttr("data", files)
	if err := rule.SquashRules(addition, target, "BUILD.bazel"); err != nil {
		return fmt.Errorf(":%s: %w", target.Name(), err)
	}
	return nil
}
