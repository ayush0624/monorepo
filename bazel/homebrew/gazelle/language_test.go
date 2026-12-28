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
	s.Equal([]string{"testdata", "@tools//:helper", "@tools//:second"}, test.AttrStrings("data"))
}

func (s *GenerationSuite) TestInstallWithoutRunfiles() {
	var cfg settings
	s.Require().NoError(cfg.apply("install :cli as demo"))
	s.Equal("cli", cfg.binary)
	s.Equal("demo", cfg.formula)
	s.Empty(cfg.files)
}

func (s *GenerationSuite) TestRejectsTrailingComma() {
	cfg := settings{binary: "cli", formula: "demo"}
	s.Error(cfg.apply("link_runfiles :cli @tools//:helper,"))
}

func (s *GenerationSuite) TestRejectsFormulaInsteadOfTarget() {
	cfg := settings{binary: "cli", formula: "demo"}
	s.ErrorContains(cfg.apply("link_runfiles demo @tools//:helper"), "no preceding brew install")
}

func (s *GenerationSuite) TestGoDataPreservesExistingFilesAcrossRuns() {
	f, err := rule.LoadData("BUILD.bazel", "publisher", []byte(`# gazelle:go_data :publisher formula.rb.tmpl
go_library(name = "publisher", data = ["existing.txt"])
`))
	s.Require().NoError(err)
	generated := rule.NewRule("go_library", "publisher")
	applyGoData(f, []*rule.Rule{generated})
	applyGoData(f, []*rule.Rule{generated})
	s.Equal([]string{"existing.txt", "formula.rb.tmpl"}, f.Rules[0].AttrStrings("data"))
	s.Equal([]string{"formula.rb.tmpl"}, generated.AttrStrings("data"))
}
