package gazelle

import (
	"testing"

	"github.com/bazelbuild/bazel-gazelle/config"
	"github.com/bazelbuild/bazel-gazelle/language"
	"github.com/bazelbuild/bazel-gazelle/rule"
	"github.com/stretchr/testify/suite"
)

type GenerationSuite struct {
	suite.Suite
	plugin language.Language
	config *config.Config
}

func TestGeneration(t *testing.T) { suite.Run(t, new(GenerationSuite)) }

func (s *GenerationSuite) SetupTest() {
	s.plugin = NewLanguage()
	s.config = config.New()
	f, err := rule.LoadData("BUILD.bazel", "cli", []byte("# gazelle:brew install :cli as demo\n# gazelle:brew link_runfiles :cli @tools//:helper, @tools//:second\n"))
	s.Require().NoError(err)
	s.plugin.Configure(s.config, "cli", f)
}

func (s *GenerationSuite) TestInstallerUsesGeneratedBinary() {
	binary := rule.NewRule("go_binary", "cli")
	result := s.plugin.GenerateRules(language.GenerateArgs{Config: s.config, OtherGen: []*rule.Rule{binary}})
	s.Require().Len(result.Gen, 1)
	install := result.Gen[0]
	s.Equal("brew_install", install.Kind())
	s.Equal("install", install.Name())
	s.Equal(":cli", install.AttrString("binary"))
	s.Equal("demo", install.AttrString("formula"))
	s.NotNil(install.Attr("runfiles"))
	s.Equal("go_binary", binary.Kind())
	s.Equal([]string{"@tools//:helper", "@tools//:second"}, binary.AttrStrings("data"))
}

func (s *GenerationSuite) TestChildTestInheritsOnlyRunfiles() {
	child := s.config.Clone()
	s.plugin.Configure(child, "cli/sub", nil)
	test := rule.NewRule("go_test", "sub_test")
	test.SetAttr("data", []string{"testdata"})
	result := s.plugin.GenerateRules(language.GenerateArgs{Config: child, OtherGen: []*rule.Rule{test}})
	s.Empty(result.Gen)
	s.Equal("go_test", test.Kind())
	s.ElementsMatch([]string{"testdata", "@tools//:helper", "@tools//:second"}, test.AttrStrings("data"))
}

func (s *GenerationSuite) TestExplicitDataAndLinkedRunfilesAreMerged() {
	s.ElementsMatch([]string{"brew", "data", "android_apk"}, s.plugin.KnownDirectives())
	file, err := rule.LoadData("BUILD.bazel", "cli", []byte(`# gazelle:brew install :cli as demo
# gazelle:brew link_runfiles :cli @tools//:helper, @tools//:second
# gazelle:data :cli config.json @tools//:helper
`))
	s.Require().NoError(err)
	cfg := config.New()
	s.plugin.Configure(cfg, "cli", file)
	binary := rule.NewRule("go_binary", "cli")
	s.plugin.GenerateRules(language.GenerateArgs{Config: cfg, File: file, OtherGen: []*rule.Rule{binary}})
	s.ElementsMatch([]string{"config.json", "@tools//:helper", "@tools//:second"}, binary.AttrStrings("data"))
}
