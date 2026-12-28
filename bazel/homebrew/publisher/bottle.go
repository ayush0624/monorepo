package publisher

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

type binary struct {
	name string
	data []byte
}

func inputs(primary string, files []string) ([]binary, string, error) {
	var binaries []binary
	seen := map[string]bool{}
	hash := sha256.New()
	for _, file := range files {
		name, path, ok := strings.Cut(file, "=")
		if !ok || !fs.ValidPath(name) || name == "." || seen[name] {
			return nil, "", fmt.Errorf("invalid or duplicate binary %q", name)
		}
		seen[name] = true
		info, err := os.Stat(path)
		if err != nil {
			return nil, "", err
		}
		if !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
			return nil, "", fmt.Errorf("%s is not executable", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, "", err
		}
		fmt.Fprintf(hash, "%s\x00%x", name, sha256.Sum256(data))
		binaries = append(binaries, binary{name, data})
	}
	if !seen[primary] {
		return nil, "", fmt.Errorf("missing primary binary %s", primary)
	}
	return binaries, fmt.Sprintf("%x", hash.Sum(nil)), nil
}

// Bottles are already built. Homebrew can pour them without a compiler.
func (f formula) bottle(w io.Writer, files []binary) error {
	gz, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	root := fmt.Sprintf("%s/%d/", f.Name, f.Version)
	if err := tw.WriteHeader(&tar.Header{Name: root + "bin/" + f.Name, Typeflag: tar.TypeSymlink, Linkname: "../libexec/" + f.Name, Mode: 0755}); err != nil {
		return err
	}
	for _, file := range files {
		path := root + "libexec/" + f.Name
		if file.name != f.Name {
			path += ".runfiles/" + file.name
		}
		if err := tw.WriteHeader(&tar.Header{Name: path, Size: int64(len(file.data)), Mode: 0755}); err != nil {
			return err
		}
		if _, err := tw.Write(file.data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}
