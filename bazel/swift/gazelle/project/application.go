package project

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"howett.net/plist"
)

const infoPlist = "resources/Info.plist"

type BundleInfo struct {
	Name        string `plist:"CFBundleName"`
	Identifier  string `plist:"CFBundleIdentifier"`
	PackageType string `plist:"CFBundlePackageType"`
	MinimumOS   string `plist:"LSMinimumSystemVersion"`
}

type Application struct {
	Bundle     BundleInfo
	MainModule string
}

// ReadApplication returns nil for directories without an application plist.
func ReadApplication(dir fs.FS) (*Application, error) {
	data, err := fs.ReadFile(dir, infoPlist)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var info BundleInfo
	if _, err := plist.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("%s: %w", infoPlist, err)
	}
	if info.PackageType != "APPL" {
		return nil, nil
	}
	if info.Name == "" || info.Identifier == "" || info.MinimumOS == "" {
		return nil, fmt.Errorf("%s: macOS apps require CFBundleName, CFBundleIdentifier and LSMinimumSystemVersion", infoPlist)
	}
	module, err := mainModule(dir)
	if err != nil {
		return nil, err
	}

	return &Application{Bundle: info, MainModule: module}, nil
}

var mainAttribute = regexp.MustCompile(`(?m)^[ \t]*@main\b`)

func mainModule(dir fs.FS) (string, error) {
	files, err := fs.Glob(dir, "app/*/*.swift")
	if err != nil {
		return "", err
	}
	var entry string
	for _, file := range files {
		if strings.HasSuffix(file, "Tests.swift") {
			continue
		}
		source, err := fs.ReadFile(dir, file)
		if err != nil {
			return "", err
		}
		if !mainAttribute.Match(source) {
			continue
		}
		if entry != "" {
			return "", fmt.Errorf("expected one @main entry point, found both %s and %s", entry, file)
		}
		entry = file
	}
	if entry == "" {
		return "", fmt.Errorf("expected an @main entry point in app/*/*.swift")
	}
	return path.Base(path.Dir(entry)), nil
}
