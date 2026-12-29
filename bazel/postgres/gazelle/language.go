// Package gazelle generates Postgres database targets from explicit BUILD directives.
package gazelle

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/ayush0624/monorepo/bazel/gazelle/directives/data"
	"github.com/bazelbuild/bazel-gazelle/config"
	"github.com/bazelbuild/bazel-gazelle/label"
	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

const (
	devKind      = "devserver"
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
}

func NewLanguage() language.Language         { return data.Wrap(&extension{}) }
func (*extension) Name() string              { return "postgres" }
func (*extension) KnownDirectives() []string { return []string{databaseKind, devKind} }

func (*extension) Loads() []rule.LoadInfo {
	return []rule.LoadInfo{
		{Name: "//bazel/postgres:defs.bzl", Symbols: []string{databaseKind, emptyKind}},
		{Name: "//bazel/devserver:defs.bzl", Symbols: []string{devKind}},
	}
}

func (*extension) Kinds() map[string]rule.KindInfo {
	return map[string]rule.KindInfo{
		databaseKind: {
			NonEmptyAttrs:  map[string]bool{"models": true, "migrations": true},
			MergeableAttrs: map[string]bool{"models": true, "migrations": true},
		},
		devKind: {
			NonEmptyAttrs: map[string]bool{"apps": true},
			MergeableAttrs: map[string]bool{
				"postgres": true, "apps": true,
				"tags": true, "target_compatible_with": true,
			},
		},
		emptyKind: {},
	}
}

func (e *extension) Configure(c *config.Config, rel string, file *rule.File) {
	parent, _ := c.Exts[e.Name()].(settings)
	next := settings{revisions: slices.Clip(parent.revisions)}
	if file != nil {
		for _, directive := range file.Directives {
			if directive.Key != databaseKind {
				continue
			}
			if err := next.add(rel, directive.Value); err != nil {
				log.Fatalf("//%s: gazelle:%s: %v", rel, databaseKind, err)
			}
		}
	}
	c.Exts[e.Name()] = next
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
	var result language.GenerateResult
	for _, db := range cfg.databases {
		target := rule.NewRule(databaseKind, db.name)
		target.SetAttr("models", db.models.String())
		target.SetAttr("migrations", db.migrations.String())
		result.Gen = append(result.Gen, target)
	}
	if args.File != nil {
		for _, directive := range args.File.Directives {
			if directive.Key != devKind {
				continue
			}
			fields := strings.Fields(directive.Value)
			if len(fields) < 3 || strings.ContainsAny(fields[0], "/:") || hasTarget(result.Gen, fields[0]) {
				log.Fatalf("//%s: expected gazelle:devserver NAME DATABASE APP [APP...], got %q", args.Rel, directive.Value)
			}
			target := rule.NewRule(devKind, fields[0])
			for i, dep := range fields[1:] {
				parsed, err := label.Parse(dep)
				if err != nil {
					log.Fatalf("//%s: gazelle:devserver: %v", args.Rel, err)
				}
				if i > 0 {
					inheritAppPlatform(target, parsed.Abs("", args.Rel), args)
				}
			}
			target.SetAttr("postgres", fields[1])
			target.SetAttr("apps", fields[2:])
			result.Gen = append(result.Gen, target)
		}
		for _, old := range args.File.Rules {
			if (old.Kind() == databaseKind || old.Kind() == devKind) && !hasTarget(result.Gen, old.Name()) {
				result.Empty = append(result.Empty, rule.NewRule(old.Kind(), old.Name()))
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

// Keep Linux CI from resolving the Apple toolchain through a devserver.
func inheritAppPlatform(server *rule.Rule, app label.Label, args language.GenerateArgs) {
	if app.Repo != "" || app.Pkg != args.Rel {
		return
	}
	for _, target := range args.OtherGen {
		if target.Kind() == "macos_application" && target.Name() == app.Name {
			server.SetAttr("tags", target.AttrStrings("tags"))
			server.SetAttr("target_compatible_with", target.AttrStrings("target_compatible_with"))
			return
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
