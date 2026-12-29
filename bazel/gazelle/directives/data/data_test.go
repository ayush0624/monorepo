package data

import (
	"testing"

	"github.com/bazelbuild/bazel-gazelle/rule"
	"github.com/stretchr/testify/suite"
)

type DataSuite struct {
	suite.Suite
	targets targets
}

func TestData(t *testing.T) { suite.Run(t, new(DataSuite)) }

func (s *DataSuite) SetupTest() { s.targets = make(targets) }

func (s *DataSuite) TestRequiresLocalTarget() {
	s.ErrorContains(s.targets.add("//app:test_crud :input"), ":TARGET FILE")
}

func (s *DataSuite) TestRequiresFiles() {
	s.ErrorContains(s.targets.add(":test_crud"), ":TARGET FILE")
}

func (s *DataSuite) TestExistingDataSurvivesRepeatedGeneration() {
	file, err := rule.LoadData("BUILD.bazel", "app", []byte(`pytest_test(name = "test_crud", data = ["fixture.json"])`))
	s.Require().NoError(err)
	s.Require().NoError(s.targets.add(":test_crud //app/db:database fixture.json"))
	s.Require().NoError(s.targets.apply(file.Rules))
	s.Require().NoError(s.targets.apply(file.Rules))
	s.ElementsMatch([]string{"fixture.json", "//app/db:database"}, file.Rules[0].AttrStrings("data"))
}
