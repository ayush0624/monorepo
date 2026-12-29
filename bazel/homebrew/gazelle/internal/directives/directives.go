// Package directives parses Homebrew and Go data directives for a Bazel package.
package directives

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bazelbuild/bazel-gazelle/label"
	"github.com/bazelbuild/bazel-gazelle/rule"
)

type Installation struct {
	Binary  string
	Formula string
}

type Settings struct {
	Install  *Installation
	Runfiles []label.Label
	GoData   map[string][]string // Files by local Go target name.
}

// Parse inherits only external runfiles, which descendant tests also need.
func Parse(parent Settings, entries []rule.Directive) (Settings, error) {
	settings := Settings{Runfiles: slices.Clone(parent.Runfiles)}
	for _, entry := range entries {
		fields := strings.Fields(entry.Value)
		switch entry.Key {
		case "brew":
			if err := settings.parseBrew(fields); err != nil {
				return Settings{}, err
			}
		case "go_data":
			if len(fields) < 2 || !strings.HasPrefix(fields[0], ":") || fields[0] == ":" {
				return Settings{}, fmt.Errorf("expected # gazelle:go_data :TARGET FILE ...")
			}
			if settings.GoData == nil {
				settings.GoData = make(map[string][]string)
			}
			target := fields[0][1:]
			settings.GoData[target] = append(settings.GoData[target], fields[1:]...)
		}
	}
	return settings, nil
}

func (s *Settings) parseBrew(fields []string) error {
	if len(fields) == 0 {
		return fmt.Errorf("expected brew install or link_runfiles")
	}
	switch fields[0] {
	case "install":
		if s.Install != nil {
			return fmt.Errorf("only one brew install directive is supported per package")
		}
		if len(fields) != 4 || fields[2] != "as" {
			return fmt.Errorf("expected # gazelle:brew install :BINARY as FORMULA")
		}
		binary, local := strings.CutPrefix(fields[1], ":")
		if !local || binary == "" {
			return fmt.Errorf("expected a local target, got %q", fields[1])
		}
		s.Install = &Installation{Binary: binary, Formula: fields[3]}
		return nil
	case "link_runfiles":
		if len(fields) < 3 {
			return fmt.Errorf("expected # gazelle:brew link_runfiles :BINARY LABEL[, LABEL ...]")
		}
		if s.Install == nil || fields[1] != ":"+s.Install.Binary {
			return fmt.Errorf("no preceding brew install for %q", fields[1])
		}
		return s.linkRunfiles(strings.Join(fields[2:], " "))
	default:
		return fmt.Errorf("unknown brew directive %q", fields[0])
	}
}

func (s *Settings) linkRunfiles(list string) error {
	for _, item := range strings.Split(list, ",") {
		name := strings.TrimSpace(item)
		file, err := label.Parse(name)
		if err != nil || file.Repo == "" {
			return fmt.Errorf("expected an external runfile label, got %q", name)
		}
		s.Runfiles = append(s.Runfiles, file)
	}
	return nil
}
