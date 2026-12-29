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
}

func (s *GenerationSuite) configure(pkg, content string) language.GenerateArgs {
	s.T().Helper()
	file, err := rule.LoadData("BUILD.bazel", pkg, []byte(content))
	s.Require().NoError(err)
	s.plugin.Configure(s.config, pkg, file)
	s.plugin.Fix(s.config, file)
	return language.GenerateArgs{Config: s.config, File: file, Rel: pkg}
}

func (s *GenerationSuite) TestExplicitLabelsForEachDatabase() {
	args := s.configure("app", `# gazelle:postgres_database primary :models //app/history
# gazelle:postgres_database logs //shared/models:events :audit
`)
	result := s.plugin.GenerateRules(args)
	s.Require().Len(result.Gen, 2)
	s.Len(result.Imports, 2)
	s.Equal("postgres_database", result.Gen[0].Kind())
	s.Equal("primary", result.Gen[0].Name())
	s.Equal(":models", result.Gen[0].AttrString("models"))
	s.Equal("//app/history", result.Gen[0].AttrString("migrations"))
	s.Equal("logs", result.Gen[1].Name())
	s.Equal("//shared/models:events", result.Gen[1].AttrString("models"))
	s.Equal(":audit", result.Gen[1].AttrString("migrations"))
}

func (s *GenerationSuite) TestOnlyDeclaredEmptyDirectoryGetsOnePlaceholder() {
	s.configure("app", `# gazelle:postgres_database first :models //app/history:versions
# gazelle:postgres_database second :other //app/history:versions
`)
	s.config = s.config.Clone()
	s.plugin.Configure(s.config, "app/history", nil)
	result := s.plugin.GenerateRules(language.GenerateArgs{Config: s.config, Rel: "app/history"})
	s.Require().Len(result.Gen, 1)
	s.Equal("empty_migrations", result.Gen[0].Kind())
	s.Equal("versions", result.Gen[0].Name())
	s.Empty(s.plugin.GenerateRules(s.configure("app/history/other", "")).Gen)
}

func (s *GenerationSuite) TestFirstRevisionReturnsOwnershipToPython() {
	s.configure("app", "# gazelle:postgres_database db :models //app/history\n")
	args := s.configure("app/history", `empty_migrations(name = "history")`)
	s.Empty(args.File.Rules)
	args.RegularFiles = []string{"initial.py"}
	args.OtherGen = []*rule.Rule{rule.NewRule("py_library", "history")}
	s.Empty(s.plugin.GenerateRules(args).Gen)
}

func (s *GenerationSuite) TestPopulatedPackageCannotBecomeAnEmptyHistory() {
	s.configure("app", "# gazelle:postgres_database db :models //app/history:missing\n")
	args := s.configure("app/history", "")
	args.RegularFiles = []string{"initial.py"}
	args.OtherGen = []*rule.Rule{rule.NewRule("py_library", "history")}
	s.Empty(s.plugin.GenerateRules(args).Gen)
}

func (s *GenerationSuite) TestExistingRevisionTargetIsPreserved() {
	s.configure("app", "# gazelle:postgres_database db :models //app/history\n")
	args := s.configure("app/history", `alias(name = "history", actual = "//published/history")`)
	s.Empty(s.plugin.GenerateRules(args).Gen)
	s.Require().Len(args.File.Rules, 1)
	s.Equal("alias", args.File.Rules[0].Kind())
}

func (s *GenerationSuite) TestLastRevisionRemovalRestoresPlaceholder() {
	s.configure("app", "# gazelle:postgres_database db :models //app/history\n")
	args := s.configure("app/history", `py_library(name = "history", srcs = ["removed.py"])`)
	args.OtherEmpty = []*rule.Rule{rule.NewRule("py_library", "history")}
	result := s.plugin.GenerateRules(args)
	s.Require().Len(result.Gen, 1)
	s.Equal("empty_migrations", result.Gen[0].Kind())
}

func (s *GenerationSuite) TestRemovingDirectiveCleansOnlyGeneratedRules() {
	args := s.configure("app", `postgres_database(name = "old", models = ":models", migrations = "//app/history")
py_library(name = "models", srcs = ["models.py"])
`)
	result := s.plugin.GenerateRules(args)
	s.Empty(result.Gen)
	s.Require().Len(result.Empty, 1)
	s.Equal("old", result.Empty[0].Name())
	child := s.configure("app/history", `empty_migrations(name = "history")`)
	s.Empty(child.File.Rules)
	s.Empty(s.plugin.GenerateRules(child).Gen)
}

func (s *GenerationSuite) TestMissingMigrationLabelIsAnError() {
	var cfg settings
	s.ErrorContains(cfg.add("app", "database :models"), "NAME MODELS MIGRATIONS")
}

func (s *GenerationSuite) TestDuplicateNameIsAnError() {
	var cfg settings
	s.Require().NoError(cfg.add("app", "db :models //app/history"))
	s.ErrorContains(cfg.add("app", "db :other //app/audit"), "duplicate")
}

func (s *GenerationSuite) TestDataForGeneratedTargets() {
	args := s.configure("app/tests", `# gazelle:data :test_crud //app/db:database fixture.json
# gazelle:data :test_crud fixture.json
# gazelle:data :store_test :input
# gazelle:data :library template.sql
`)
	crud := rule.NewRule("py_test", "test_crud")
	store := rule.NewRule("go_test", "store_test")
	ping := rule.NewRule("py_test", "test_ping")
	library := rule.NewRule("py_library", "library")
	args.OtherGen = []*rule.Rule{crud, store, ping, library}
	s.plugin.GenerateRules(args)
	s.ElementsMatch([]string{"//app/db:database", "fixture.json"}, crud.AttrStrings("data"))
	s.Equal([]string{":input"}, store.AttrStrings("data"))
	s.Nil(ping.Attr("data"))
	s.Equal([]string{"template.sql"}, library.AttrStrings("data"))
}

func (s *GenerationSuite) TestGoLibraryDataIsLocalToThePackage() {
	args := s.configure("publisher", `# gazelle:data :publisher formula.rb.tmpl
# gazelle:data :publisher extra.txt
go_library(name = "publisher", data = ["existing.txt"])
`)
	generated := rule.NewRule("go_library", "publisher")
	args.OtherGen = []*rule.Rule{generated}
	s.plugin.GenerateRules(args)
	s.ElementsMatch([]string{"existing.txt", "formula.rb.tmpl", "extra.txt"}, args.File.Rules[0].AttrStrings("data"))
	s.ElementsMatch([]string{"formula.rb.tmpl", "extra.txt"}, generated.AttrStrings("data"))

	child := s.configure("publisher/sub", "")
	child.OtherGen = []*rule.Rule{rule.NewRule("go_library", "publisher")}
	s.plugin.GenerateRules(child)
	s.Nil(child.OtherGen[0].Attr("data"))
}

func (s *GenerationSuite) TestDevserverGroupsApplications() {
	args := s.configure("app", "# gazelle:devserver dev //app/db:database :backend //web:frontend\n")
	result := s.plugin.GenerateRules(args)
	s.Require().Len(result.Gen, 1)
	s.Equal("devserver", result.Gen[0].Kind())
	s.Equal("dev", result.Gen[0].Name())
	s.Equal("//app/db:database", result.Gen[0].AttrString("postgres"))
	s.Equal([]string{":backend", "//web:frontend"}, result.Gen[0].AttrStrings("apps"))
}

func (s *GenerationSuite) TestDevserverInheritsBundledAppPlatform() {
	args := s.configure("app", `# gazelle:devserver dev :database :backend :Desktop
# gazelle:devserver portable :database //other:Desktop
`)
	app := rule.NewRule("macos_application", "Desktop")
	app.SetAttr("tags", []string{"macos-bundle"})
	app.SetAttr("target_compatible_with", []string{"@platforms//os:macos"})
	args.OtherGen = []*rule.Rule{app}

	result := s.plugin.GenerateRules(args)
	s.Require().Len(result.Gen, 2)
	s.Equal([]string{"macos-bundle"}, result.Gen[0].AttrStrings("tags"))
	s.Equal([]string{"@platforms//os:macos"}, result.Gen[0].AttrStrings("target_compatible_with"))
	s.Nil(result.Gen[1].Attr("tags"))
	s.Nil(result.Gen[1].Attr("target_compatible_with"))
}

func (s *GenerationSuite) TestRemovedDevserver() {
	args := s.configure("app", `devserver(name="dev", postgres=":database", apps=[":app"])`)
	result := s.plugin.GenerateRules(args)
	s.Require().Len(result.Empty, 1)
	s.Equal("devserver", result.Empty[0].Kind())
}
