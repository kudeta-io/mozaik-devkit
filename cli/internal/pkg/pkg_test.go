package pkg

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func names(t *testing.T, archive []byte) []string {
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for _, f := range r.File {
		list = append(list, f.Name)
	}
	sort.Strings(list)
	return list
}

func TestSourceArchiveSendsTheSelectedModulesOnlyAndIsDeterministic(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		p := filepath.Join(dir, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(body), 0o644)
	}
	write("package-manifest.json", `{"modules":[{"path":"./modules/base/"}]}`)
	write("modules/base/manifest.json", "{}")
	write("modules/other/manifest.json", "{}")
	write("README.md", "readme")
	write("checksums.sha256", "generated")
	write(".env", "SECRET=1")
	write("build/out.json", "{}")
	write("node_modules/x/index.js", "")
	a, err := SourceArchive(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"README.md", "checksums.sha256", "modules/base/manifest.json", "package-manifest.json"}; !reflect.DeepEqual(names(t, a), want) {
		t.Fatal(names(t, a))
	}
	// The folder's own checksums.sha256 is replaced by one computed from the files sent.
	z, _ := zip.NewReader(bytes.NewReader(a), int64(len(a)))
	for _, f := range z.File {
		if f.Name != "checksums.sha256" {
			continue
		}
		r, _ := f.Open()
		sums, _ := io.ReadAll(r)
		if want := fmt.Sprintf("%x  README.md\n", sha256.Sum256([]byte("readme"))); !strings.Contains(string(sums), want) || strings.Contains(string(sums), "generated") {
			t.Fatalf("checksums.sha256: %s", sums)
		}
	}
	b, _ := SourceArchive(dir)
	if !bytes.Equal(a, b) {
		t.Fatal("not deterministic")
	}
	os.Symlink(filepath.Join(dir, "README.md"), filepath.Join(dir, "modules/base/link.md"))
	if _, err := SourceArchive(dir); err == nil {
		t.Fatal("symlinks are refused")
	}
}
