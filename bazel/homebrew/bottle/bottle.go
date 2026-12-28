// Package bottle packages a Bazel binary and its runfiles in Homebrew's keg layout.
package bottle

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

type Bottle struct {
	name        string
	files       []binary
	fingerprint string
}

type binary struct {
	name string
	data []byte
}

// Load snapshots the files so the fingerprint covers exactly what Write archives.
func Load(name string, files []string) (*Bottle, error) {
	b := &Bottle{name: name}
	seen := make(map[string]bool)
	hash := sha256.New()
	for _, file := range files {
		logical, path, ok := strings.Cut(file, "=")
		if !ok || !fs.ValidPath(logical) || logical == "." || seen[logical] {
			return nil, fmt.Errorf("invalid or duplicate binary %q", logical)
		}
		seen[logical] = true
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
			return nil, fmt.Errorf("%s is not executable", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(hash, "%s\x00%x", logical, sha256.Sum256(data))
		b.files = append(b.files, binary{name: logical, data: data})
	}
	if !seen[name] {
		return nil, fmt.Errorf("missing primary binary %s", name)
	}
	b.fingerprint = fmt.Sprintf("%x", hash.Sum(nil))
	return b, nil
}

func (b *Bottle) Fingerprint() string {
	return b.fingerprint
}

func (b *Bottle) Write(w io.Writer, version int) error {
	gz, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	root := fmt.Sprintf("%s/%d/", b.name, version)
	link := &tar.Header{
		Name:     root + "bin/" + b.name,
		Typeflag: tar.TypeSymlink,
		Linkname: "../libexec/" + b.name,
		Mode:     0755,
	}
	if err := tw.WriteHeader(link); err != nil {
		return err
	}
	for _, file := range b.files {
		path := root + "libexec/" + b.name
		if file.name != b.name {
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
