// Package gazelle generates Android packages from manifest and Java source labels.
package gazelle

import (
	"fmt"
	"log"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/bazelbuild/bazel-gazelle/label"
	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

const apkKind = "android_apk"

var packageName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)

type wrapper struct{ language.Language }

// Wrap adds package-local APK generation to the host tools plugin.
func Wrap(plugin language.Language) language.Language {
	return &wrapper{Language: plugin}
}

func (w *wrapper) KnownDirectives() []string {
	return append(slices.Clip(w.Language.KnownDirectives()), apkKind)
}

func (w *wrapper) Loads() []rule.LoadInfo {
	return append(slices.Clip(w.Language.Loads()), rule.LoadInfo{
		Name: "//bazel/android:defs.bzl", Symbols: []string{apkKind},
	})
}

func (w *wrapper) Kinds() map[string]rule.KindInfo {
	kinds := map[string]rule.KindInfo{
		apkKind: {
			NonEmptyAttrs:  map[string]bool{"manifest": true, "srcs": true},
			MergeableAttrs: map[string]bool{"jni": true, "custom_package": true, "manifest": true, "srcs": true, "visibility": true},
		},
	}
	maps.Copy(kinds, w.Language.Kinds())
	return kinds
}

func (w *wrapper) GenerateRules(args language.GenerateArgs) language.GenerateResult {
	result := w.Language.GenerateRules(args)
	if args.File != nil {
		if err := generateAPKs(args.File, &result); err != nil {
			log.Fatalf("//%s: gazelle:%s: %v", args.Rel, apkKind, err)
		}
	}
	return result
}

func generateAPKs(file *rule.File, result *language.GenerateResult) error {
	declared := make(map[string]bool)
	for _, d := range file.Directives {
		if d.Key != apkKind {
			continue
		}
		fields := strings.Fields(d.Value)
		if len(fields) < 4 || strings.ContainsAny(fields[0], "/:") {
			return fmt.Errorf("expected NAME CUSTOM_PACKAGE MANIFEST SOURCE ..., got %q", d.Value)
		}
		name, pkg := fields[0], fields[1]
		if !packageName.MatchString(pkg) {
			return fmt.Errorf("invalid Android package %q", pkg)
		}
		if !strings.HasSuffix(fields[2], ".xml") {
			return fmt.Errorf("expected XML manifest, got %q", fields[2])
		}
		if declared[name] {
			return fmt.Errorf("duplicate target %q", name)
		}
		for _, input := range fields[2:] {
			if _, err := label.Parse(strings.TrimPrefix(input, "jni=")); err != nil {
				return err
			}
		}
		declared[name] = true
		target := rule.NewRule(apkKind, name)
		target.SetAttr("custom_package", pkg)
		target.SetAttr("manifest", fields[2])
		var sources, jni []string
		for _, input := range fields[3:] {
			if strings.HasPrefix(input, "jni=") {
				jni = append(jni, strings.TrimPrefix(input, "jni="))
			} else {
				sources = append(sources, input)
			}
		}
		if len(sources) == 0 {
			return fmt.Errorf("expected at least one Java source for %s", name)
		}
		target.SetAttr("srcs", sources)
		if len(jni) > 0 {
			target.SetAttr("jni", jni)
		}
		target.SetAttr("visibility", []string{"//visibility:public"})
		result.Gen = append(result.Gen, target)
		result.Imports = append(result.Imports, nil)
	}
	for _, old := range file.Rules {
		if old.Kind() == apkKind && !declared[old.Name()] {
			result.Empty = append(result.Empty, rule.NewRule(apkKind, old.Name()))
		}
	}
	return nil
}
