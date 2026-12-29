package gazelle

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/ayush0624/monorepo/common/go/runfiles"
)

// SwiftPM publishes library products. Module targets may be private or
// belong to several products, so resolve imports to their public products.
type dependencyIndex struct {
	Products []product
	Modules  []swiftModule
}

type product struct {
	Identity string
	Name     string
	Type     string
	Label    string
}

type swiftModule struct {
	Name     string   `json:"c99name"`
	Identity string   `json:"package_identity"`
	Products []string `json:"product_memberships"`
}

func packageImports() (map[string][]string, error) {
	file, err := runfiles.Path("swift_deps_info/swift_deps_index.json")
	if err != nil {
		return nil, err
	}
	contents, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var index dependencyIndex
	if err := json.Unmarshal(contents, &index); err != nil {
		return nil, fmt.Errorf("reading SwiftPM dependency index: %w", err)
	}
	return index.imports(), nil
}

func (index dependencyIndex) imports() map[string][]string {
	deps := map[string][]string{"BazelRunfiles": {"@build_bazel_rules_swift//swift/runfiles"}}
	for _, m := range index.Modules {
		for _, p := range index.Products {
			if p.Type != "library" || p.Identity != m.Identity || !slices.Contains(m.Products, p.Name) {
				continue
			}
			if p.Name != m.Name && slices.Contains(m.Products, m.Name) {
				continue
			}
			deps[m.Name] = append(deps[m.Name], p.Label)
		}
	}
	return deps
}
