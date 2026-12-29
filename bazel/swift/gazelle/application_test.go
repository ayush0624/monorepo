package gazelle

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/stretchr/testify/suite"
	"howett.net/plist"
)

type ApplicationSuite struct {
	suite.Suite
	args language.GenerateArgs
	info map[string]string
}

func TestApplication(t *testing.T) { suite.Run(t, new(ApplicationSuite)) }

func (s *ApplicationSuite) SetupTest() {
	s.args = language.GenerateArgs{Dir: s.T().TempDir(), Rel: "projects/demo", Subdirs: []string{"app", "resources"}}
	s.info = map[string]string{
		"CFBundlePackageType":    "APPL",
		"CFBundleName":           "Demo",
		"CFBundleIdentifier":     "com.example.Demo",
		"LSMinimumSystemVersion": "13.0",
	}
}

func (s *ApplicationSuite) write(name, contents string) {
	s.T().Helper()
	file := filepath.Join(s.args.Dir, name)
	s.Require().NoError(os.MkdirAll(filepath.Dir(file), 0700))
	s.Require().NoError(os.WriteFile(file, []byte(contents), 0600))
}

func (s *ApplicationSuite) writeInfo() {
	s.T().Helper()
	data, err := plist.Marshal(s.info, plist.XMLFormat)
	s.Require().NoError(err)
	s.write("resources/Info.plist", string(data))
}

func (s *ApplicationSuite) TestApplicationUsesBundleMetadataAndEntryModule() {
	s.writeInfo()
	s.write("app/Model/Data.swift", "// @main")
	s.write("app/Model/DataTests.swift", "@main")
	s.write("app/Views/App.swift", "import SwiftUI\n@main struct Demo: App {}")
	result := NewLanguage().GenerateRules(s.args)
	s.Require().Len(result.Gen, 1)
	app := result.Gen[0]
	s.Equal("macos_application", app.Kind())
	s.Equal([]string{"macos-bundle"}, app.AttrStrings("tags"))
	s.Equal("Demo", app.Name())
	s.Equal("com.example.Demo", app.AttrString("bundle_id"))
	s.Equal("13.0", app.AttrString("minimum_os_version"))
	s.Equal([]string{"//projects/demo/resources:Info.plist"}, app.AttrStrings("infoplists"))
	s.Equal([]string{"@platforms//os:macos"}, app.AttrStrings("target_compatible_with"))
	s.Equal([]string{"//projects/demo/app/Views"}, app.AttrStrings("deps"))
}
