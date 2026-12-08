package sources

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/pkg"
)

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func moduleManifest(key, namespace string) string {
	return `{"apiVersion":"mozaik.kudeta.io/tenant-configuration-module/v1","kind":"TenantConfigurationModule",` +
		`"metadata":{"key":"` + key + `","name":"` + key + `"},"definitionNamespace":"` + namespace + `",` +
		`"role":"business-capability","definitions":{"intakeProfiles":"src/intake-profiles"}}`
}

func module(key, namespace string) map[string]string {
	return map[string]string{
		"manifest.json":                    moduleManifest(key, namespace),
		"src/intake-profiles/default.json": `{"key":"` + namespace + `.default"}`,
		"README.md":                        "# " + key + "\n",
		".hidden/notes.txt":                "never sent",
	}
}

func prefixed(prefix string, files map[string]string) map[string]string {
	out := map[string]string{}
	for name, body := range files {
		out[prefix+name] = body
	}
	return out
}

// manifest writes a package manifest in the CLI's layout from selections.
func manifest(t *testing.T, dir string, selections ...*ojson.Object) {
	t.Helper()
	list := make([]any, len(selections))
	for i, s := range selections {
		list[i] = s
	}
	data, err := ojson.Indented(ojson.O(
		"apiVersion", "mozaik.kudeta.io/tenant-configuration-package/v2",
		"kind", "TenantConfigurationPackage",
		"metadata", ojson.O("key", "example", "version", "1.0.0", "name", "Example"),
		"modules", list))
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, map[string]string{"package-manifest.json": string(data)})
}

func isolateGit(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.com",
		"-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false", "-c", "init.defaultBranch=main"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// repository creates a local git repository holding files, committed and tagged v1.
func repository(t *testing.T, files map[string]string) (string, string) {
	t.Helper()
	isolateGit(t)
	dir := filepath.Join(t.TempDir(), "modules-repo")
	os.MkdirAll(dir, 0o755)
	git(t, dir, "init", "--quiet")
	write(t, dir, files)
	git(t, dir, "add", "--all")
	git(t, dir, "commit", "--quiet", "-m", "modules")
	git(t, dir, "tag", "v1")
	return dir, git(t, dir, "rev-parse", "HEAD")
}

func files(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if d.Type().IsRegular() {
			rel, _ := filepath.Rel(root, p)
			data, _ := os.ReadFile(p)
			out[filepath.ToSlash(rel)] = string(data)
		}
		return nil
	})
	return out
}

type fixture struct {
	workspace, pkg, repo, commit, cache string
}

// sourced builds a package selecting base in the package, crm from a local folder outside it
// and billing from a git repository.
func sourced(t *testing.T) fixture {
	repo, commit := repository(t, prefixed("modules/billing/", module("billing", "billing")))
	f := fixture{workspace: t.TempDir(), repo: repo, commit: commit, cache: t.TempDir()}
	f.pkg = filepath.Join(f.workspace, "configurations", "default")
	write(t, filepath.Join(f.workspace, "shared", "crm"), module("crm", "crm"))
	write(t, f.pkg, prefixed("modules/base/", module("base", "base")))
	write(t, f.pkg, map[string]string{"AGENTS.md": "notes\n", "modules/unused/manifest.json": "{}"})
	manifest(t, f.pkg,
		ojson.O("namespace", "base", "key", "base", "path", "modules/base"),
		ojson.O("namespace", "crm", "key", "crm", "source", ojson.O("path", "../../shared/crm")),
		ojson.O("namespace", "billing", "key", "billing", "version", "1.0.0",
			"source", ojson.O("git", repo, "ref", "v1", "dir", "modules/billing")))
	return f
}

func (f fixture) options() Options { return Options{Cache: f.cache} }

func TestAssembledPackageEqualsTheModulesCopiedInByHand(t *testing.T) {
	f := sourced(t)
	a, err := Assemble(f.pkg, f.options())
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if a.Dir == f.pkg {
		t.Fatal("a package with sources is assembled in a copy")
	}
	// The same package, written by hand: modules copied in, selections naming their path.
	hand := filepath.Join(t.TempDir(), "default")
	write(t, hand, prefixed("modules/base/", module("base", "base")))
	write(t, hand, map[string]string{"AGENTS.md": "notes\n", "modules/unused/manifest.json": "{}"})
	crm := module("crm", "crm")
	billing := module("billing", "billing")
	delete(crm, ".hidden/notes.txt")
	delete(billing, ".hidden/notes.txt")
	write(t, hand, prefixed("modules/crm/", crm))
	write(t, hand, prefixed("modules/billing/", billing))
	manifest(t, hand,
		ojson.O("namespace", "base", "key", "base", "path", "modules/base"),
		ojson.O("namespace", "crm", "key", "crm", "path", "modules/crm"),
		ojson.O("namespace", "billing", "key", "billing", "version", "1.0.0", "path", "modules/billing"))
	got, want := files(t, a.Dir), files(t, hand)
	delete(want, "modules/base/.hidden/notes.txt")
	if len(got) != len(want) {
		t.Fatalf("files differ:\n%v\n%v", keys(got), keys(want))
	}
	for name, body := range want {
		if got[name] != body {
			t.Fatalf("%s differs:\n%q\n%q", name, got[name], body)
		}
	}
	x, err := pkg.SourceArchive(a.Dir)
	if err != nil {
		t.Fatal(err)
	}
	y, err := pkg.SourceArchive(hand)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(x, y) {
		t.Fatal("the archives differ")
	}
	if _, err := os.Stat(filepath.Join(a.Dir, LockFile)); err == nil {
		t.Fatal("the lock is not part of the package")
	}
	if got := a.Display("modules/crm/src/x.json"); got != "modules/crm/src/x.json (../../shared/crm/src/x.json)" {
		t.Fatal(got)
	}
	if got := a.Display("modules/base/manifest.json"); got != "modules/base/manifest.json" {
		t.Fatal(got)
	}
	dir := a.Dir
	a.Close()
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("Close removes the copy")
	}
}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestAPackageWithoutSourcesIsUsedAsItIs(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, prefixed("modules/base/", module("base", "base")))
	manifest(t, dir, ojson.O("namespace", "base", "key", "base", "path", "modules/base"))
	before := files(t, dir)
	a, err := Assemble(dir, Options{Cache: filepath.Join(t.TempDir(), "unused")})
	if err != nil {
		t.Fatal(err)
	}
	if a.Dir != dir || a.Close() != nil {
		t.Fatal(a.Dir)
	}
	after := files(t, dir)
	if len(before) != len(after) {
		t.Fatal("nothing is written next to a package without sources")
	}
	if _, err := os.Stat(filepath.Join(t.TempDir(), "unused")); err == nil {
		t.Fatal("no cache is created")
	}
	// An unreadable manifest is left to the package checks, as before.
	os.WriteFile(filepath.Join(dir, "package-manifest.json"), []byte("{"), 0o644)
	if a, err := Assemble(dir, Options{}); err != nil || a.Dir != dir {
		t.Fatal(err)
	}
	if _, err := Assemble(dir, Options{Update: true}); err == nil {
		t.Fatal("sources update needs a manifest")
	}
}

func readLockFile(t *testing.T, dir string) lockFile {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, LockFile))
	if err != nil {
		t.Fatal(err)
	}
	var lock lockFile
	if err := json.Unmarshal(data, &lock); err != nil {
		t.Fatal(err)
	}
	return lock
}

func assemble(t *testing.T, dir string, o Options) *Assembly {
	t.Helper()
	a, err := Assemble(dir, o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	return a
}

func TestTheLockMakesGitSourcesReproducible(t *testing.T) {
	f := sourced(t)
	var log bytes.Buffer
	o := f.options()
	o.Log = &log
	first := assemble(t, f.pkg, o)
	lock := readLockFile(t, f.pkg)
	entry := lock.Modules["billing"]
	if len(lock.Modules) != 1 || entry.Commit != f.commit || entry.Ref != "v1" || entry.Dir != "modules/billing" || entry.Git != f.repo || len(entry.SHA256) != 64 {
		t.Fatalf("%+v", lock)
	}
	if !strings.Contains(log.String(), LockFile) || len(first.Resolved) != 1 || !first.Resolved[0].Changed {
		t.Fatal(log.String(), first.Resolved)
	}
	// The tag moves; builds keep the locked commit, and need no fetch once it is cached.
	write(t, f.repo, map[string]string{"modules/billing/README.md": "changed\n"})
	git(t, f.repo, "commit", "--quiet", "-am", "change")
	git(t, f.repo, "tag", "-f", "v1")
	moved := git(t, f.repo, "rev-parse", "HEAD")
	log.Reset()
	second := assemble(t, f.pkg, o)
	if body, _ := os.ReadFile(filepath.Join(second.Dir, "modules/billing/README.md")); string(body) != "# billing\n" {
		t.Fatalf("the lock is used: %q", body)
	}
	if log.Len() != 0 || second.Resolved[0].Changed {
		t.Fatal("an unchanged lock is not rewritten")
	}
	// A fresh cache fetches the locked commit by its id.
	fresh := o
	fresh.Cache = t.TempDir()
	if body, _ := os.ReadFile(filepath.Join(assemble(t, f.pkg, fresh).Dir, "modules/billing/README.md")); string(body) != "# billing\n" {
		t.Fatalf("the locked commit is fetched: %q", body)
	}
	// A lock whose content hash does not match is refused.
	tampered := lock
	tampered.Modules = map[string]lockEntry{"billing": entry}
	e := tampered.Modules["billing"]
	e.SHA256 = strings.Repeat("0", 64)
	tampered.Modules["billing"] = e
	data, _ := json.Marshal(tampered)
	os.WriteFile(filepath.Join(f.pkg, LockFile), data, 0o644)
	if _, err := Assemble(f.pkg, o); err == nil || !strings.Contains(err.Error(), `module selection "billing"`) || !strings.Contains(err.Error(), "sha256") {
		t.Fatal(err)
	}
	// sources update re-resolves the ref and rewrites the lock.
	u := o
	u.Update = true
	u.Keys = []string{"billing"}
	updated := assemble(t, f.pkg, u)
	if c := readLockFile(t, f.pkg).Modules["billing"].Commit; c != moved {
		t.Fatal(c)
	}
	if body, _ := os.ReadFile(filepath.Join(updated.Dir, "modules/billing/README.md")); string(body) != "changed\n" {
		t.Fatalf("%q", body)
	}
	if !updated.Resolved[0].Changed || updated.Resolved[0].Commit != moved {
		t.Fatal(updated.Resolved)
	}
	u.Keys = []string{"crm"}
	if _, err := Assemble(f.pkg, u); err == nil || !strings.Contains(err.Error(), "no module selection with a git source has the key crm") {
		t.Fatal(err)
	}
	// The ref changed in the manifest but not in the lock: refused until updated.
	git(t, f.repo, "tag", "v2")
	manifest(t, f.pkg,
		ojson.O("namespace", "base", "key", "base", "path", "modules/base"),
		ojson.O("namespace", "billing", "key", "billing", "source", ojson.O("git", f.repo, "ref", "v2", "dir", "modules/billing")))
	_, err := Assemble(f.pkg, o)
	if err == nil || !strings.Contains(err.Error(), `module selection "billing"`) || !strings.Contains(err.Error(), "mozaik sources update --key billing") {
		t.Fatal(err)
	}
	u.Keys = nil
	assemble(t, f.pkg, u)
	if r := readLockFile(t, f.pkg).Modules["billing"].Ref; r != "v2" {
		t.Fatal(r)
	}
	// A commit id works as a ref; without git sources the lock goes.
	manifest(t, f.pkg,
		ojson.O("namespace", "base", "key", "base", "path", "modules/base"),
		ojson.O("namespace", "billing", "key", "billing", "source", ojson.O("git", f.repo, "ref", f.commit, "dir", "modules/billing/")))
	assemble(t, f.pkg, u)
	if l := readLockFile(t, f.pkg).Modules["billing"]; l.Commit != f.commit || l.Dir != "modules/billing" {
		t.Fatalf("%+v", l)
	}
	manifest(t, f.pkg,
		ojson.O("namespace", "base", "key", "base", "path", "modules/base"),
		ojson.O("namespace", "crm", "key", "crm", "source", ojson.O("path", "../../shared/crm")))
	assemble(t, f.pkg, u)
	if _, err := os.Stat(filepath.Join(f.pkg, LockFile)); err == nil {
		t.Fatal("a lock without git sources is removed")
	}
}

func TestRefusalsNameTheSelection(t *testing.T) {
	isolateGit(t)
	linked, _ := repository(t, map[string]string{
		"crm/manifest.json":        moduleManifest("crm", "crm"),
		"crm/src/a.json":           "{}",
		"plain/manifest.json":      moduleManifest("crm", "crm"),
		"other/manifest.json":      moduleManifest("other", "crm"),
		"missing/readme.md":        "no manifest",
		"namespaced/manifest.json": moduleManifest("crm", "sales"),
	})
	os.Symlink("a.json", filepath.Join(linked, "crm/src/link.json"))
	git(t, linked, "add", "--all")
	git(t, linked, "commit", "--quiet", "-m", "link")
	gitSource := func(dir string) *ojson.Object {
		return ojson.O("namespace", "crm", "key", "crm", "source", ojson.O("git", linked, "ref", "HEAD", "dir", dir))
	}
	local := func(p string) *ojson.Object {
		return ojson.O("namespace", "crm", "key", "crm", "source", ojson.O("path", p))
	}
	cases := []struct {
		name     string
		setup    func(dir string)
		selected []*ojson.Object
		message  string
	}{
		{"local symlink", func(dir string) {
			write(t, dir, prefixed("../shared/crm/", module("crm", "crm")))
			os.Symlink("README.md", filepath.Join(dir, "../shared/crm/link.md"))
		}, []*ojson.Object{local("../shared/crm")}, "symbolic link"},
		{"linked folder", func(dir string) {
			write(t, dir, prefixed("../shared/real/", module("crm", "crm")))
			os.Symlink("real", filepath.Join(dir, "../shared/crm"))
		}, []*ojson.Object{local("../shared/crm")}, "symbolic link"},
		{"git symlink", nil, []*ojson.Object{gitSource("crm")}, "symbolic link"},
		{"absolute path", nil, []*ojson.Object{local("/etc")}, "absolute"},
		{"dir escaping", nil, []*ojson.Object{gitSource("crm/../../outside")}, `uses ".."`},
		{"absolute dir", nil, []*ojson.Object{gitSource("/crm")}, "inside the repository"},
		{"missing manifest local", func(dir string) {
			write(t, dir, map[string]string{"../shared/crm/readme.md": "x"})
		}, []*ojson.Object{local("../shared/crm")}, "no manifest.json"},
		{"missing manifest git", nil, []*ojson.Object{gitSource("missing")}, "no manifest.json"},
		{"missing dir", nil, []*ojson.Object{gitSource("absent")}, "holds no files"},
		{"missing folder", nil, []*ojson.Object{local("../absent")}, "no such folder"},
		{"other key", nil, []*ojson.Object{gitSource("other")}, `metadata.key "other", not "crm"`},
		{"other namespace", nil, []*ojson.Object{gitSource("namespaced")}, `definitionNamespace "sales", not "crm"`},
		{"same folder twice", func(dir string) {
			write(t, dir, prefixed("../shared/crm/", module("crm", "crm")))
		}, []*ojson.Object{local("../shared/crm"),
			ojson.O("namespace", "sales", "key", "crm", "source", ojson.O("path", "../shared/crm"))}, "produces modules/crm"},
		{"sourced and in the package", func(dir string) {
			write(t, dir, prefixed("../shared/crm/", module("crm", "crm")))
		}, []*ojson.Object{ojson.O("namespace", "base", "key", "base", "path", "modules/crm"), local("../shared/crm")}, "produces modules/crm"},
		{"source and another path", nil, []*ojson.Object{ojson.O("namespace", "crm", "key", "crm", "path", "modules/elsewhere",
			"source", ojson.O("path", "../shared/crm"))}, `remove "path"`},
		{"existing folder", func(dir string) {
			write(t, dir, prefixed("../shared/crm/", module("crm", "crm")))
			write(t, dir, map[string]string{"modules/crm/manifest.json": moduleManifest("crm", "crm")})
		}, []*ojson.Object{local("../shared/crm")}, "already has a folder modules/crm"},
		{"path and git", nil, []*ojson.Object{ojson.O("namespace", "crm", "key", "crm",
			"source", ojson.O("git", linked, "ref", "HEAD", "path", "x"))}, "not both"},
		{"no ref", nil, []*ojson.Object{ojson.O("namespace", "crm", "key", "crm",
			"source", ojson.O("git", linked))}, "source ref"},
		{"option as url", nil, []*ojson.Object{ojson.O("namespace", "crm", "key", "crm",
			"source", ojson.O("git", "--upload-pack=x", "ref", "main"))}, "repository URL"},
		{"key as a path", nil, []*ojson.Object{ojson.O("namespace", "crm", "key", "../crm",
			"source", ojson.O("path", "../shared/crm"))}, "not a module key"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "package")
			if c.setup != nil {
				c.setup(dir)
			}
			manifest(t, dir, c.selected...)
			_, err := Assemble(dir, Options{Cache: t.TempDir()})
			if err == nil || !strings.Contains(err.Error(), "module selection ") || !strings.Contains(err.Error(), c.message) {
				t.Fatalf("want %q, got %v", c.message, err)
			}
			t.Log(err)
			if _, statErr := os.Stat(filepath.Join(dir, LockFile)); statErr == nil {
				t.Fatal("a refused package writes no lock")
			}
		})
	}
}

func TestGitSubmodulesAreRefused(t *testing.T) {
	inner, _ := repository(t, map[string]string{"manifest.json": moduleManifest("crm", "crm")})
	outer, _ := repository(t, map[string]string{"crm/manifest.json": moduleManifest("crm", "crm")})
	git(t, outer, "-c", "protocol.file.allow=always", "submodule", "--quiet", "add", inner, "crm/vendor")
	git(t, outer, "commit", "--quiet", "-m", "submodule")
	dir := t.TempDir()
	manifest(t, dir, ojson.O("namespace", "crm", "key", "crm", "source", ojson.O("git", outer, "ref", "HEAD", "dir", "crm")))
	if _, err := Assemble(dir, Options{Cache: t.TempDir()}); err == nil || !strings.Contains(err.Error(), "submodule") {
		t.Fatal(err)
	}
}

func TestTreeHashIsStable(t *testing.T) {
	a := TreeHash(map[string][]byte{"b": []byte("2"), "a": []byte("1")})
	b := TreeHash(map[string][]byte{"a": []byte("1"), "b": []byte("2")})
	if a != b || a == TreeHash(map[string][]byte{"a": []byte("1"), "b": []byte("3")}) {
		t.Fatal(a, b)
	}
}
