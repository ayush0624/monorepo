package directives

import (
	"testing"

	"github.com/bazelbuild/bazel-gazelle/rule"
	"github.com/stretchr/testify/suite"
)

type ParseSuite struct {
	suite.Suite
	install rule.Directive
}

func TestParse(t *testing.T) { suite.Run(t, new(ParseSuite)) }

func (s *ParseSuite) SetupTest() {
	s.install = rule.Directive{Key: "brew", Value: "install :cli as demo"}
}

func (s *ParseSuite) TestInstallWithoutRunfiles() {
	settings, err := Parse(Settings{}, []rule.Directive{s.install})
	s.Require().NoError(err)
	s.Equal(&Installation{Binary: "cli", Formula: "demo"}, settings.Install)
	s.Empty(settings.Runfiles)
}

func (s *ParseSuite) TestRejectsTrailingComma() {
	_, err := Parse(Settings{}, []rule.Directive{
		s.install,
		{Key: "brew", Value: "link_runfiles :cli @tools//:helper,"},
	})
	s.ErrorContains(err, "expected an external runfile label")
}

func (s *ParseSuite) TestRejectsFormulaInsteadOfTarget() {
	_, err := Parse(Settings{}, []rule.Directive{
		s.install,
		{Key: "brew", Value: "link_runfiles demo @tools//:helper"},
	})
	s.ErrorContains(err, "no preceding brew install")
}

func (s *ParseSuite) TestRejectsDuplicateInstalls() {
	_, err := Parse(Settings{}, []rule.Directive{s.install, s.install})
	s.ErrorContains(err, "only one brew install")
}
