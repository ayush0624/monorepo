// Package gazelle generates Postgres targets and adds runtime data to generated rules.
package gazelle

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/bazelbuild/bazel-gazelle/config"
	"github.com/bazelbuild/bazel-gazelle/label"
	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

const (
	databaseKind = "postgres_database"
	emptyKind    = "empty_migrations"
)

type extension struct{ language.BaseLang }

type declaration struct {
	name       string
	models     label.Label
	migrations label.Label
}

type settings struct {
	databases []declaration
	revisions []label.Label
	data      map[string][]string
}

func NewLanguage() language.Language         { return &extension{} }
func (*extension) Name() string              { return "postgres" }
func (*extension) KnownDirectives() []string { return []string{databaseKind, "data"} }

func (*extension) Loads() []rule.LoadInfo {
	return []rule.LoadInfo{{Name: "//bazel/postgres:defs.bzl", Symbols: []string{databaseKind, emptyKind}}}
}

func (*extension) Kinds() map[string]rule.KindInfo {
	return map[string]rule.KindInfo{
		databaseKind: {
			NonEmptyAttrs:  map[string]bool{"models": true, "migrations": true},
			MergeableAttrs: map[string]bool{"models": true, "migrations": true},
		},
		emptyKind: {},
	}
}

func (e *extension) Configure(c *config.Config, rel string, file *rule.File) {
	parent, _ := c.Exts[e.Name()].(settings)
	next := settings{revisions: slices.Clip(parent.revisions)}
	if file != nil {
		for _, directive := range file.Directives {
			var err error
			switch directive.Key {
			case databaseKind:
				err = next.add(rel, directive.Value)
			case "data":
				err = next.addData(directive.Value)
			}
			if err != nil {
				log.Fatalf("//%s: gazelle:%s: %v", rel, directive.Key, err)
			}
		}
	}
	c.Exts[e.Name()] = next
}

func (s *settings) addData(value string) error {
	fields := strings.Fields(value)
	if len(fields) < 2 || !strings.HasPrefix(fields[0], ":") || fields[0] == ":" {
		return fmt.Errorf("expected :TARGET FILE ..., got %q", value)
	}
	if s.data == nil {
		s.data = make(map[string][]string)
	}
	name := fields[0][1:]
	for _, file := range fields[1:] {
		if !slices.Contains(s.data[name], file) {
			s.data[name] = append(s.data[name], file)
		}
	}
	return nil
}

func (s *settings) add(pkg, value string) error {
	fields := strings.Fields(value)
	if len(fields) != 3 || strings.ContainsAny(fields[0], "/:") {
		return fmt.Errorf("expected NAME MODELS MIGRATIONS, got %q", value)
	}
	for _, db := range s.databases {
		if db.name == fields[0] {
			return fmt.Errorf("duplicate Postgres database %q", db.name)
		}
	}
	models, err := label.Parse(fields[1])
	if err != nil {
		return err
	}
	migrations, err := label.Parse(fields[2])
	if err != nil {
		return err
	}
	s.databases = append(s.databases, declaration{name: fields[0], models: models, migrations: migrations})
	target := migrations.Abs("", pkg)
	if target.Pkg != pkg && !slices.Contains(s.revisions, target) {
		s.revisions = append(s.revisions, target)
	}
	return nil
}

// Fix runs before Python checks for name collisions. Release placeholders so
// Python can claim their names when the first revision appears.
func (*extension) Fix(_ *config.Config, file *rule.File) {
	changed := false
	for _, target := range file.Rules {
		if target.Kind() == emptyKind && !target.ShouldKeep() {
			target.Delete()
			changed = true
		}
	}
	if changed {
		file.Sync()
	}
}

func (e *extension) GenerateRules(args language.GenerateArgs) language.GenerateResult {
	cfg := args.Config.Exts[e.Name()].(settings)
	// Language plugins may preserve existing data on merge. Update both copies.
	cfg.attachData(args.OtherGen, args.Rel)
	if args.File != nil {
		cfg.attachData(args.File.Rules, args.Rel)
	}
	var result language.GenerateResult
	for _, db := range cfg.databases {
		target := rule.NewRule(databaseKind, db.name)
		target.SetAttr("models", db.models.String())
		target.SetAttr("migrations", db.migrations.String())
		result.Gen = append(result.Gen, target)
	}
	if args.File != nil {
		for _, old := range args.File.Rules {
			if old.Kind() == databaseKind && !hasTarget(result.Gen, old.Name()) {
				result.Empty = append(result.Empty, rule.NewRule(databaseKind, old.Name()))
			}
		}
	}
	for _, revisions := range cfg.revisions {
		if revisions.Repo == "" && revisions.Pkg == args.Rel && needsPlaceholder(args, revisions.Name) {
			result.Gen = append(result.Gen, rule.NewRule(emptyKind, revisions.Name))
		}
	}
	result.Imports = make([]any, len(result.Gen))
	return result
}

func (s settings) attachData(targets []*rule.Rule, pkg string) {
	for _, target := range targets {
		files := s.data[target.Name()]
		if len(files) == 0 {
			continue
		}
		data := rule.NewRule(target.Kind(), target.Name())
		data.SetAttr("data", files)
		if err := rule.SquashRules(data, target, pkg+"/BUILD.bazel"); err != nil {
			log.Fatalf("//%s:%s: gazelle:data: %v", pkg, target.Name(), err)
		}
	}
}

func needsPlaceholder(args language.GenerateArgs, name string) bool {
	if hasTarget(args.OtherGen, name) {
		return false
	}
	if args.File != nil && hasTarget(args.File.Rules, name) && !hasTarget(args.OtherEmpty, name) {
		return false
	}
	// Never mask a misspelled label or an unexpected Python generation mode.
	return !slices.ContainsFunc(args.RegularFiles, func(file string) bool {
		return strings.HasSuffix(file, ".py")
	})
}

func hasTarget(targets []*rule.Rule, name string) bool {
	return slices.ContainsFunc(targets, func(target *rule.Rule) bool {
		return target.Name() == name
	})
}
