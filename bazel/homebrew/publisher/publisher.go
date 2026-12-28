// Package publisher writes a local bottle before making its formula available.
package publisher

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/ayush0624/monorepo/bazel/homebrew/bottle"
)

type Publisher struct {
	dir string
}

func New(dir string) *Publisher {
	return &Publisher{dir: dir}
}

func (p *Publisher) Publish(name string, files []string) error {
	f, err := readFormula(p.dir, name)
	if err != nil {
		return err
	}
	build, err := bottle.Load(name, files)
	if err != nil {
		return err
	}
	unchanged := f.Fingerprint == build.Fingerprint()
	if !unchanged {
		f.Version++
		f.Fingerprint = build.Fingerprint()
	}
	dest := filepath.Join(p.dir, f.Filename())
	if _, err := os.Stat(dest); err == nil && unchanged {
		return nil
	}

	hash := sha256.New()
	err = writeAtomic(dest, func(w io.Writer) error {
		return build.Write(io.MultiWriter(w, hash), f.Version)
	})
	if err != nil {
		return err
	}
	f.SHA256 = fmt.Sprintf("%x", hash.Sum(nil))
	return f.save()
}

func writeAtomic(path string, write func(io.Writer) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".publish-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = write(tmp)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}
