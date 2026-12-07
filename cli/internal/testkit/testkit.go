// Package testkit finds the devkit and its contracts for tests, in the monorepo and in an
// exported devkit alike.
package testkit

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"testing/fstest"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/kit"
)

// Devkit is the devkit folder this test file belongs to.
func Devkit() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "../../.."))
}

// Kit is the real devkit with its contracts, recorded under a test identity when the
// contracts carry none (a monorepo checkout has no contracts.json).
func Kit(t *testing.T) *kit.Kit {
	t.Helper()
	real, err := kit.FromDir(Devkit())
	if err != nil {
		t.Fatal(err)
	}
	contracts := fstest.MapFS{}
	read := func(p string) error {
		data, err := fs.ReadFile(real.Contracts, p)
		contracts[p] = &fstest.MapFile{Data: data}
		return err
	}
	err = fs.WalkDir(real.Contracts, "schema", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return read(p)
	})
	if err == nil {
		err = read("module-schemas.json")
	}
	if err != nil {
		t.Fatal(err)
	}
	if _, statErr := fs.Stat(real.Contracts, "contracts.json"); statErr == nil {
		if err := read("contracts.json"); err != nil {
			t.Fatal(err)
		}
	} else {
		contracts["contracts.json"] = &fstest.MapFile{Data: []byte(`{"version": "test", "contentSha256": "` + Hex('f') + `"}`)}
	}
	return &kit.Kit{Docs: os.DirFS(Devkit()), Contracts: contracts}
}

// Hex is a 64-character digest made of one letter.
func Hex(c byte) string {
	b := make([]byte, 64)
	for i := range b {
		b[i] = c
	}
	return string(b)
}

// Copy copies a folder.
func Copy(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		target := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}
