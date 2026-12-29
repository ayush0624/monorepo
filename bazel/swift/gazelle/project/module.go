// Package project discovers Swift modules and application bundles without
// depending on Bazel labels or Gazelle's rule representation.
package project

import (
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
)

type Module struct {
	Name    string
	Sources []string
	Imports []string
}

type Package struct {
	Library Module
	Tests   []Module
}

// ReadPackage consumes only files Gazelle included in the current directory.
// Production sources share a module. Each test file is its own executable.
func ReadPackage(dir fs.FS, name string, files []string) (Package, error) {
	pkg := Package{Library: Module{Name: name}}
	for _, file := range files {
		stem, ok := strings.CutSuffix(file, ".swift")
		if !ok || file == "Package.swift" {
			continue
		}
		data, err := fs.ReadFile(dir, file)
		if err != nil {
			return Package{}, fmt.Errorf("read Swift source: %w", err)
		}
		if strings.HasSuffix(stem, "Tests") {
			test := Module{Name: stem}
			test.addSource(file, data)
			pkg.Tests = append(pkg.Tests, test)
		} else {
			pkg.Library.addSource(file, data)
		}
	}
	slices.Sort(pkg.Library.Sources)
	return pkg, nil
}

func (m *Module) addSource(name string, data []byte) {
	m.Sources = append(m.Sources, name)
	for _, match := range importLine.FindAllSubmatch(data, -1) {
		m.Imports = append(m.Imports, string(match[1]))
	}
}

// Include @testable imports and imports of specific declarations, such as
// "import struct BudgetCore.Transaction".
var importLine = regexp.MustCompile(`(?m)^[ \t]*(?:@testable[ \t]+)?import[ \t]+(?:(?:class|enum|func|let|protocol|struct|typealias|var)[ \t]+)?(\w+)`)

func (m Module) Dependencies() []string {
	imports := slices.Clone(m.Imports)
	slices.Sort(imports)
	return slices.Compact(imports)
}
