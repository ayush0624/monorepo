package publisher

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

type PublisherSuite struct {
	suite.Suite
	repo, formula, exe string
	publisher          *Publisher
}

func TestPublisher(t *testing.T) { suite.Run(t, new(PublisherSuite)) }

func (s *PublisherSuite) SetupTest() {
	s.repo = s.T().TempDir()
	s.publisher = New(s.repo)
	s.formula = filepath.Join(s.repo, "Formula", "my-tool.rb")
	s.exe = filepath.Join(s.repo, "binary")
}

func (s *PublisherSuite) publish(content string) string {
	s.T().Helper()
	s.Require().NoError(os.WriteFile(s.exe, []byte(content), 0755))
	s.Require().NoError(s.publisher.Publish("my-tool", []string{"my-tool=" + s.exe}))
	data, err := os.ReadFile(s.formula)
	s.Require().NoError(err)
	return string(data)
}

func (s *PublisherSuite) TestIdenticalBuildKeepsVersion() {
	first := s.publish("one")
	s.Contains(first, "class MyTool < Formula")
	s.Equal(first, s.publish("one"))
}

func (s *PublisherSuite) TestChangedBuildIncrementsVersion() {
	s.publish("one")
	s.Contains(s.publish("two"), "version \"2\"")
}

func (s *PublisherSuite) TestUnmanagedFormula() {
	s.Require().NoError(os.Mkdir(filepath.Dir(s.formula), 0755))
	s.Require().NoError(os.WriteFile(s.formula, []byte("user formula"), 0644))
	s.ErrorContains(s.publisher.Publish("my-tool", nil), "unmanaged")
}
