package installer

import (
	"archive/zip"
	"fmt"
	"slices"
	"strings"
)

func nativeABIs(apk string) ([]string, error) {
	reader, err := zip.OpenReader(apk)
	if err != nil {
		return nil, fmt.Errorf("open APK: %w", err)
	}
	defer reader.Close()
	var abis []string
	hasManifest := false
	for _, file := range reader.File {
		if file.Name == "AndroidManifest.xml" {
			hasManifest = true
		}
		parts := strings.Split(file.Name, "/")
		if len(parts) == 3 && parts[0] == "lib" && strings.HasSuffix(parts[2], ".so") && !slices.Contains(abis, parts[1]) {
			abis = append(abis, parts[1])
		}
	}
	if !hasManifest {
		return nil, fmt.Errorf("%s has no Android manifest", apk)
	}
	return abis, nil
}

func checkCompatibility(api int, deviceABIs string, apkABIs []string) error {
	if api < 25 {
		return fmt.Errorf("Fire OS 6 or newer required (device API %d, minimum 25)", api)
	}
	if len(apkABIs) == 0 {
		return nil
	}
	for abi := range strings.SplitSeq(deviceABIs, ",") {
		if slices.Contains(apkABIs, abi) {
			return nil
		}
	}
	return fmt.Errorf("device ABIs %s cannot run APK ABIs %v", deviceABIs, apkABIs)
}
