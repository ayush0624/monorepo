// Package gazelle generates Android packages and host tests.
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

const (
	apkKind       = "android_apk"
	srcsDirective = "android_srcs"
	jniDirective  = "android_jni"
	jvmDirective  = "android_jvm_test"
	hostTag       = "android-host"
)

var packageName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)

type wrapper struct{ language.Language }

// Wrap adds package-local APK and test generation to the host tools plugin.
func Wrap(plugin language.Language) language.Language {
	return &wrapper{Language: plugin}
}

func (w *wrapper) KnownDirectives() []string {
	return append(slices.Clip(w.Language.KnownDirectives()), apkKind, srcsDirective, jniDirective, jvmDirective)
}

func (w *wrapper) Loads() []rule.LoadInfo {
	return append(slices.Clip(w.Language.Loads()), rule.LoadInfo{
		Name: "//bazel/android:defs.bzl", Symbols: []string{apkKind},
	}, rule.LoadInfo{Name: "@rules_java//java:java_test.bzl", Symbols: []string{"java_test"}})
}

func (w *wrapper) Kinds() map[string]rule.KindInfo {
	kinds := map[string]rule.KindInfo{
		"java_test": {
			NonEmptyAttrs:  map[string]bool{"srcs": true},
			MergeableAttrs: map[string]bool{"srcs": true, "main_class": true, "use_testrunner": true, "tags": true},
		},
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
		if err := generateAndroidRules(args.File, &result); err != nil {
			log.Fatalf("//%s: %v", args.Rel, err)
		}
	}
	return result
}

func generateAndroidRules(file *rule.File, result *language.GenerateResult) error {
	declared := make(map[string]*rule.Rule)
	for _, d := range file.Directives {
		fields := strings.Fields(d.Value)
		var target *rule.Rule
		var err error
		switch d.Key {
		case apkKind:
			target, err = apkRule(fields, d.Value)
		case jvmDirective:
			target, err = testRule(fields)
		default:
			continue
		}
		if err != nil {
			return fmt.Errorf("gazelle:%s: %w", d.Key, err)
		}
		if _, ok := declared[target.Name()]; ok {
			return fmt.Errorf("duplicate target %q", target.Name())
		}
		declared[target.Name()] = target
		result.Gen = append(result.Gen, target)
		result.Imports = append(result.Imports, nil)
	}
	if err := addAPKInputs(file, declared); err != nil {
		return err
	}
	for _, old := range file.Rules {
		// Only manage generic Java targets carrying our ownership tag.
		ownedTest := old.Kind() == "java_test" && slices.Contains(old.AttrStrings("tags"), hostTag)
		current := declared[old.Name()]
		if (old.Kind() == apkKind || ownedTest) && (current == nil || current.Kind() != old.Kind()) {
			result.Empty = append(result.Empty, rule.NewRule(old.Kind(), old.Name()))
		}
	}
	return nil
}

func testRule(fields []string) (*rule.Rule, error) {
	if len(fields) < 3 || strings.ContainsAny(fields[0], "/:") || !packageName.MatchString(fields[1]) {
		return nil, fmt.Errorf("expected NAME MAIN_CLASS SOURCE ...")
	}
	name, inputs := fields[0], fields[2:]
	target := rule.NewRule("java_test", name)
	target.SetAttr("main_class", fields[1])
	target.SetAttr("tags", []string{hostTag})
	target.SetAttr("use_testrunner", false)
	target.SetAttr("srcs", inputs)
	for _, input := range inputs {
		if _, err := label.Parse(input); err != nil {
			return nil, err
		}
		if input == ":"+name || input == name {
			return nil, fmt.Errorf("target %q references itself", name)
		}
	}
	return target, nil
}

func apkRule(fields []string, value string) (*rule.Rule, error) {
	if len(fields) < 3 || strings.ContainsAny(fields[0], "/:") {
		return nil, fmt.Errorf("expected NAME CUSTOM_PACKAGE MANIFEST [SOURCE ...], got %q", value)
	}
	name, pkg := fields[0], fields[1]
	if !packageName.MatchString(pkg) {
		return nil, fmt.Errorf("invalid Android package %q", pkg)
	}
	if !strings.HasSuffix(fields[2], ".xml") {
		return nil, fmt.Errorf("expected XML manifest, got %q", fields[2])
	}
	for _, input := range fields[2:] {
		if _, err := label.Parse(strings.TrimPrefix(input, "jni=")); err != nil {
			return nil, err
		}
	}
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
	if len(sources) > 0 {
		target.SetAttr("srcs", sources)
	}
	if len(jni) > 0 {
		target.SetAttr("jni", jni)
	}
	target.SetAttr("visibility", []string{"//visibility:public"})

	return target, nil
}

// Resolve input groups after all declarations so their order relative to the APK is immaterial.
func addAPKInputs(file *rule.File, declared map[string]*rule.Rule) error {
	for _, d := range file.Directives {
		if d.Key != srcsDirective && d.Key != jniDirective {
			continue
		}
		fields := strings.Fields(d.Value)
		if len(fields) < 2 {
			return fmt.Errorf("gazelle:%s: expected NAME LABEL ...", d.Key)
		}
		target := declared[fields[0]]
		if target == nil || target.Kind() != apkKind {
			return fmt.Errorf("gazelle:%s: unknown android_apk %q", d.Key, fields[0])
		}
		for _, input := range fields[1:] {
			if _, err := label.Parse(input); err != nil {
				return fmt.Errorf("gazelle:%s: %w", d.Key, err)
			}
		}
		attr := strings.TrimPrefix(d.Key, "android_")
		target.SetAttr(attr, append(target.AttrStrings(attr), fields[1:]...))
	}
	for _, target := range declared {
		if target.Kind() == apkKind && len(target.AttrStrings("srcs")) == 0 {
			return fmt.Errorf("gazelle:android_apk: expected at least one Java source for %s", target.Name())
		}
	}
	return nil
}
