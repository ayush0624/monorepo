package project

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
	"howett.net/plist"
)

type ApplicationSuite struct {
	suite.Suite
	dir  string
	info map[string]string
}

func TestApplication(t *testing.T) { suite.Run(t, new(ApplicationSuite)) }

func (s *ApplicationSuite) SetupTest() {
	s.dir = s.T().TempDir()
	s.info = map[string]string{
		"CFBundlePackageType":    "APPL",
		"CFBundleName":           "Demo",
		"CFBundleIdentifier":     "com.example.Demo",
		"LSMinimumSystemVersion": "13.0",
	}
}

func (s *ApplicationSuite) write(name, contents string) {
	s.T().Helper()
	file := filepath.Join(s.dir, name)
	s.Require().NoError(os.MkdirAll(filepath.Dir(file), 0700))
	s.Require().NoError(os.WriteFile(file, []byte(contents), 0600))
}

func (s *ApplicationSuite) writeInfo() {
	s.T().Helper()
	data, err := plist.Marshal(s.info, plist.XMLFormat)
	s.Require().NoError(err)
	s.write("resources/Info.plist", string(data))
}

func (s *ApplicationSuite) TestNonApplicationBundleIsSkipped() {
	s.info["CFBundlePackageType"] = "FMWK"
	s.writeInfo()
	app, err := ReadApplication(os.DirFS(s.dir))
	s.Require().NoError(err)
	s.Nil(app)
}

func (s *ApplicationSuite) TestMissingMetadataNamesRequiredKey() {
	delete(s.info, "LSMinimumSystemVersion")
	s.writeInfo()
	_, err := ReadApplication(os.DirFS(s.dir))
	s.ErrorContains(err, "LSMinimumSystemVersion")
}

func (s *ApplicationSuite) TestMissingEntryPoint() {
	s.writeInfo()
	_, err := ReadApplication(os.DirFS(s.dir))
	s.ErrorContains(err, "@main")
}

func (s *ApplicationSuite) TestMultipleEntryPointsNameBothFiles() {
	s.writeInfo()
	s.write("app/One/First.swift", "@main")
	s.write("app/Two/Second.swift", "@main")
	_, err := ReadApplication(os.DirFS(s.dir))
	s.ErrorContains(err, "First.swift")
	s.ErrorContains(err, "Second.swift")
}
