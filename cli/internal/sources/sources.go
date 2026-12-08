// Package sources assembles a package whose module selections take a module from outside the
// package folder: a local folder or a folder of a git repository. The result is an ordinary
// package (each such module copied to modules/<key>, the selection naming that path and no
// source), so every command that reads a package works on it unchanged and the tenant never
// sees a source.
package sources

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/pkg"
)

// LockFile sits next to package-manifest.json and records each git source's commit and content.
const LockFile = "mozaik.sources.lock.json"

const manifestFile = "package-manifest.json"

var (
	moduleKey = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
	commitID  = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
)

// Options says how sources are resolved.
type Options struct {
	// Update re-resolves git sources from their ref instead of the lock, and rewrites it.
	Update bool
	// Keys limits Update to these selections; all git sources when empty.
	Keys []string
	// Cache is the folder holding fetched repositories; by default <user cache>/mozaik/sources.
	Cache string
	// Git is the git executable; "git" by default.
	Git string
	// Log receives notices, such as a lock entry being written.
	Log io.Writer
}

// Resolved describes one git source after resolution.
type Resolved struct {
	Key, Git, Ref, Dir, Commit string
	// Changed is true when the lock had no entry, or another commit, for this selection.
	Changed bool
}

// Assembly is the package to work on: the folder itself when nothing has a source, otherwise a
// temporary folder that Close removes.
type Assembly struct {
	Dir      string
	Resolved []Resolved
	origins  map[string]string
	temp     string
}

// Close removes the assembled copy, if one was made.
func (a *Assembly) Close() error {
	if a == nil || a.temp == "" {
		return nil
	}
	return os.RemoveAll(a.temp)
}

// Display names a package file (slash path) for a person: a file of a module that came from a
// source also says where it came from.
func (a *Assembly) Display(name string) string {
	for prefix, origin := range a.origins {
		if strings.HasPrefix(name, prefix) {
			return name + " (" + origin + strings.TrimPrefix(name, prefix) + ")"
		}
	}
	return name
}

type selection struct {
	index          int
	namespace, key string
	source         *ojson.Object
	label          string
}

func (s selection) fail(format string, args ...any) error {
	return fmt.Errorf("%s: %s", s.label, fmt.Sprintf(format, args...))
}

// Assemble resolves the module sources of the package in dir. Without any source (and without
// Update) it returns dir itself and reads nothing else.
func Assemble(dir string, o Options) (*Assembly, error) {
	data, err := os.ReadFile(filepath.Join(dir, manifestFile))
	if err != nil {
		if o.Update {
			return nil, err
		}
		return &Assembly{Dir: dir}, nil
	}
	manifest, err := ojson.ParseObject(data)
	if err != nil {
		if o.Update {
			return nil, fmt.Errorf("%s: %w", manifestFile, err)
		}
		return &Assembly{Dir: dir}, nil
	}
	modules, _ := manifest.Values["modules"].([]any)
	var all []selection
	sourced := false
	for i, item := range modules {
		m, ok := item.(*ojson.Object)
		if !ok {
			continue
		}
		s := selection{index: i, namespace: m.String("namespace"), key: m.String("key")}
		s.label = fmt.Sprintf("module selection %q (namespace %q, modules[%d])", s.key, s.namespace, i)
		if v, has := m.Get("source"); has {
			sourced = true
			if s.source, ok = v.(*ojson.Object); !ok {
				return nil, s.fail("source must be an object")
			}
		}
		all = append(all, s)
	}
	if !sourced {
		if o.Update {
			return nil, errors.New("no module selection in " + manifestFile + " has a source")
		}
		return &Assembly{Dir: dir}, nil
	}
	// Every selection's folder: two selections cannot produce the same modules/<key>.
	owners := map[string]string{}
	for _, s := range all {
		m := modules[s.index].(*ojson.Object)
		p, hasPath := m.Values["path"].(string)
		if s.source != nil {
			if !moduleKey.MatchString(s.key) {
				return nil, s.fail("the key is not a module key (lowercase letters, digits, dots, underscores and hyphens)")
			}
			target := "modules/" + s.key
			if hasPath && path.Clean(p) != target {
				return nil, s.fail("a selection with a source gets path %q; remove \"path\": %q or set it to %q", target, p, target)
			}
			p, hasPath = target, true
		}
		if !hasPath {
			continue
		}
		clean := path.Clean(strings.TrimPrefix(p, "./"))
		if other, taken := owners[clean]; taken {
			return nil, s.fail("it produces %s, as %s does; give one of them another key", clean, other)
		}
		owners[clean] = s.label
		if s.source != nil {
			if _, err := os.Lstat(filepath.Join(dir, "modules", s.key)); err == nil {
				return nil, s.fail("the package already has a folder modules/%s, which its source would overwrite; remove that folder or the source", s.key)
			}
		}
	}
	lock, err := readLock(dir)
	if err != nil {
		return nil, err
	}
	only := map[string]bool{}
	for _, k := range o.Keys {
		only[k] = true
	}
	next := lockFile{LockVersion: 1, Modules: map[string]lockEntry{}}
	files := map[string]map[string][]byte{}
	origins := map[string]string{}
	var resolved []Resolved
	for _, s := range all {
		if s.source == nil {
			continue
		}
		if err := checkFields(s); err != nil {
			return nil, err
		}
		var tree map[string][]byte
		if _, isGit := s.source.Get("git"); isGit {
			update := o.Update && (len(only) == 0 || only[s.key])
			delete(only, s.key)
			entry, r, t, err := o.resolveGit(s, lock.Modules[s.key], update)
			if err != nil {
				return nil, err
			}
			tree = t
			next.Modules[s.key] = entry
			resolved = append(resolved, r)
			origins["modules/"+s.key+"/"] = entry.Git + " " + entry.Ref + ":" + path.Join(entry.Dir, ".") + "/"
		} else {
			local := s.source.String("path")
			if tree, err = readLocal(dir, s, local); err != nil {
				return nil, err
			}
			origins["modules/"+s.key+"/"] = path.Clean(filepath.ToSlash(local)) + "/"
		}
		if err := checkManifest(s, tree); err != nil {
			return nil, err
		}
		files[s.key] = tree
	}
	if len(only) > 0 {
		var names []string
		for k := range only {
			names = append(names, k)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("no module selection with a git source has the key %s", strings.Join(names, ", "))
	}
	if err := writeLock(dir, lock, next, o.Log); err != nil {
		return nil, err
	}
	temp, err := os.MkdirTemp("", "mozaik-package-")
	if err != nil {
		return nil, err
	}
	a := &Assembly{Dir: temp, Resolved: resolved, origins: origins, temp: temp}
	if err := a.write(dir, manifest, modules, all, files); err != nil {
		a.Close()
		return nil, err
	}
	return a, nil
}

func (a *Assembly) write(dir string, manifest *ojson.Object, modules []any, all []selection, files map[string]map[string][]byte) error {
	if err := copyPackage(dir, a.Dir); err != nil {
		return err
	}
	for key, tree := range files {
		for name, data := range tree {
			p := filepath.Join(a.Dir, "modules", key, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(p, data, 0o644); err != nil {
				return err
			}
		}
	}
	// The selection keeps its fields and order; the source becomes the generated path.
	for _, s := range all {
		if s.source == nil {
			continue
		}
		old := modules[s.index].(*ojson.Object)
		rewritten := ojson.NewObject()
		for _, k := range old.Keys {
			switch k {
			case "source":
				if _, has := old.Get("path"); !has {
					rewritten.Set("path", "modules/"+s.key)
				}
			case "path":
				rewritten.Set("path", "modules/"+s.key)
			default:
				rewritten.Set(k, old.Values[k])
			}
		}
		modules[s.index] = rewritten
	}
	manifest.Set("modules", modules)
	data, err := ojson.Indented(manifest)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(a.Dir, manifestFile), data, 0o644)
}

// copyPackage copies the package as it is, except the lock and the files no package sends.
func copyPackage(from, to string) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == from {
			return nil
		}
		rel, _ := filepath.Rel(from, p)
		if pkg.Skipped(d.Name()) || rel == LockFile || rel == manifestFile {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(to, rel)
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			// Kept as a link: the package checks refuse it as they do without sources.
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case d.IsDir():
			return os.MkdirAll(target, 0o755)
		case d.Type().IsRegular():
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(target, data, 0o644)
		}
		return nil
	})
}

func checkFields(s selection) error {
	allowed := map[string]bool{"path": true}
	if _, isGit := s.source.Get("git"); isGit {
		allowed = map[string]bool{"git": true, "ref": true, "dir": true}
		if _, both := s.source.Get("path"); both {
			return s.fail("a source names either a path or a git repository, not both")
		}
	}
	for _, k := range s.source.Keys {
		if !allowed[k] {
			return s.fail("unknown source field %q (a source has path, or git, ref and dir)", k)
		}
		if _, ok := s.source.Values[k].(string); !ok {
			return s.fail("source %s must be a string", k)
		}
	}
	return nil
}

// readLocal reads a module folder given relative to the package; it may lie outside it.
func readLocal(dir string, s selection, local string) (map[string][]byte, error) {
	if strings.TrimSpace(local) == "" {
		return nil, s.fail("source path is empty")
	}
	if filepath.IsAbs(local) || strings.HasPrefix(local, "/") || strings.HasPrefix(local, `\`) || filepath.VolumeName(local) != "" {
		return nil, s.fail("source path %q is absolute; give it relative to the package folder", local)
	}
	root := filepath.Join(dir, filepath.FromSlash(local))
	info, err := os.Lstat(root)
	if err != nil {
		return nil, s.fail("source path %q: no such folder (%s)", local, root)
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return nil, s.fail("source path %q is a symbolic link; symbolic links are not supported in module sources", local)
	}
	if !info.IsDir() {
		return nil, s.fail("source path %q is not a folder", local)
	}
	tree := map[string][]byte{}
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		name := filepath.ToSlash(rel)
		if pkg.Skipped(d.Name()) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return s.fail("%s is a symbolic link in source path %q; symbolic links are not supported in module sources", name, local)
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return s.fail("%s in source path %q is not a regular file", name, local)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		tree[name] = data
		return nil
	})
	return tree, err
}

// checkManifest refuses a module whose own manifest is missing or names another module.
func checkManifest(s selection, tree map[string][]byte) error {
	data, ok := tree["manifest.json"]
	if !ok {
		return s.fail("its source has no manifest.json at the module root")
	}
	var m struct {
		Metadata struct {
			Key string `json:"key"`
		} `json:"metadata"`
		DefinitionNamespace *string `json:"definitionNamespace"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return s.fail("its source's manifest.json is not valid JSON: %v", err)
	}
	if m.Metadata.Key != s.key {
		return s.fail("its source's manifest.json has metadata.key %q, not %q", m.Metadata.Key, s.key)
	}
	if m.DefinitionNamespace != nil && *m.DefinitionNamespace != s.namespace {
		return s.fail("its source's manifest.json has definitionNamespace %q, not %q", *m.DefinitionNamespace, s.namespace)
	}
	return nil
}

// TreeHash is the sha256 of a module tree: one "<sha256 of content>  <path>" line per file,
// sorted by path, as in checksums.sha256.
func TreeHash(tree map[string][]byte) string {
	names := make([]string, 0, len(tree))
	for name := range tree {
		names = append(names, name)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, name := range names {
		fmt.Fprintf(h, "%x  %s\n", sha256.Sum256(tree[name]), name)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// The lock records git sources only, keyed by the selection's key.
type lockEntry struct {
	Git    string `json:"git"`
	Ref    string `json:"ref"`
	Dir    string `json:"dir"`
	Commit string `json:"commit"`
	SHA256 string `json:"sha256"`
}

type lockFile struct {
	LockVersion int                  `json:"lockVersion"`
	Modules     map[string]lockEntry `json:"modules"`
}

func readLock(dir string) (lockFile, error) {
	lock := lockFile{LockVersion: 1, Modules: map[string]lockEntry{}}
	data, err := os.ReadFile(filepath.Join(dir, LockFile))
	if errors.Is(err, fs.ErrNotExist) {
		return lock, nil
	}
	if err != nil {
		return lock, err
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return lock, fmt.Errorf("%s: %w", LockFile, err)
	}
	if lock.LockVersion != 1 {
		return lock, fmt.Errorf("%s: unsupported lockVersion %d", LockFile, lock.LockVersion)
	}
	if lock.Modules == nil {
		lock.Modules = map[string]lockEntry{}
	}
	return lock, nil
}

// writeLock rewrites the lock when its content changes; without git sources it removes it.
func writeLock(dir string, old, next lockFile, log io.Writer) error {
	file := filepath.Join(dir, LockFile)
	if len(next.Modules) == 0 {
		if len(old.Modules) == 0 {
			return nil
		}
		err := os.Remove(file)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if current, err := os.ReadFile(file); err == nil && bytes.Equal(current, data) {
		return nil
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		return err
	}
	if log != nil {
		fmt.Fprintln(log, "mozaik: wrote "+LockFile+"; commit it with the package")
	}
	return nil
}

func (o Options) resolveGit(s selection, locked lockEntry, update bool) (lockEntry, Resolved, map[string][]byte, error) {
	want := lockEntry{Git: s.source.String("git"), Ref: s.source.String("ref")}
	if strings.TrimSpace(want.Git) == "" || strings.HasPrefix(want.Git, "-") {
		return want, Resolved{}, nil, s.fail("source git must name a repository URL")
	}
	if strings.TrimSpace(want.Ref) == "" || strings.HasPrefix(want.Ref, "-") {
		return want, Resolved{}, nil, s.fail("source ref must name a tag, branch or commit")
	}
	dir := s.source.String("dir")
	if strings.HasPrefix(dir, "/") || strings.HasPrefix(dir, `\`) || filepath.VolumeName(dir) != "" || strings.Contains(dir, `\`) {
		return want, Resolved{}, nil, s.fail("source dir %q must be a path inside the repository, with forward slashes", dir)
	}
	if strings.Contains("/"+dir+"/", "/../") {
		return want, Resolved{}, nil, s.fail("source dir %q uses \"..\"; give the module folder from the repository root, inside it", dir)
	}
	clean := path.Clean(dir)
	if clean == "." {
		clean = ""
	}
	want.Dir = clean
	r := Resolved{Key: s.key, Git: want.Git, Ref: want.Ref, Dir: want.Dir}
	repo, err := o.repo(want.Git)
	if err != nil {
		return want, r, nil, s.fail("%v", err)
	}
	hasLock := locked.Commit != ""
	if hasLock && !update && (locked.Git != want.Git || locked.Ref != want.Ref || locked.Dir != want.Dir) {
		return want, r, nil, s.fail("its source is now %s %s:%s but %s records %s %s:%s; run `mozaik sources update --key %s` to resolve it again",
			want.Git, want.Ref, show(want.Dir), LockFile, locked.Git, locked.Ref, show(locked.Dir), s.key)
	}
	if hasLock && !update {
		if !commitID.MatchString(locked.Commit) {
			return want, r, nil, s.fail("%s records an invalid commit %q", LockFile, locked.Commit)
		}
		if !repo.has(locked.Commit) {
			if err := repo.fetch(locked.Commit); err != nil {
				// Some servers refuse a commit by id; the ref may still point at it.
				commit, refErr := repo.resolve(want.Ref)
				if refErr != nil {
					return want, r, nil, s.fail("cannot fetch commit %s of %s: %v", locked.Commit, want.Git, err)
				}
				if commit != locked.Commit {
					return want, r, nil, s.fail("%s records commit %s for %s, which cannot be fetched, and %s now points at %s; run `mozaik sources update --key %s`",
						LockFile, locked.Commit, want.Ref, want.Ref, commit, s.key)
				}
			}
		}
		want.Commit = locked.Commit
	} else {
		commit, err := repo.resolve(want.Ref)
		if err != nil {
			return want, r, nil, s.fail("cannot fetch %s %s: %v", want.Git, want.Ref, err)
		}
		want.Commit = commit
	}
	repo.keep(want.Commit)
	tree, err := repo.tree(s, want.Commit, want.Dir)
	if err != nil {
		return want, r, nil, err
	}
	want.SHA256 = TreeHash(tree)
	if hasLock && !update && want.SHA256 != locked.SHA256 {
		return want, r, nil, s.fail("the content of %s at commit %s does not match the sha256 in %s; run `mozaik sources update --key %s` if the change is expected",
			show(want.Dir), want.Commit, LockFile, s.key)
	}
	r.Commit = want.Commit
	r.Changed = locked.Commit != want.Commit || locked.SHA256 != want.SHA256 || locked.Git != want.Git || locked.Ref != want.Ref || locked.Dir != want.Dir
	return want, r, tree, nil
}

func show(dir string) string {
	if dir == "" {
		return "."
	}
	return dir
}

type repo struct {
	git, dir, url string
}

func (o Options) repo(url string) (*repo, error) {
	cache := o.Cache
	if cache == "" {
		base, err := os.UserCacheDir()
		if err != nil {
			return nil, err
		}
		cache = filepath.Join(base, "mozaik", "sources")
	}
	git := o.Git
	if git == "" {
		git = "git"
	}
	sum := sha256.Sum256([]byte(url))
	r := &repo{git: git, dir: filepath.Join(cache, hex.EncodeToString(sum[:16])+".git"), url: url}
	if _, err := os.Stat(filepath.Join(r.dir, "HEAD")); err != nil {
		if err := os.MkdirAll(r.dir, 0o755); err != nil {
			return nil, err
		}
		if _, err := r.run(nil, "init", "--bare", "--quiet"); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// run calls the user's git in the cache repository; its environment (GIT_*, credential
// helpers, SSH settings) applies unchanged.
func (r *repo) run(stdin io.Reader, args ...string) ([]byte, error) {
	cmd := exec.Command(r.git, append([]string{"-C", r.dir}, args...)...)
	cmd.Stdin = stdin
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("git %s: %s", args[0], message)
	}
	return stdout.Bytes(), nil
}

func (r *repo) has(commit string) bool {
	_, err := r.run(nil, "cat-file", "-e", commit+"^{commit}")
	return err == nil
}

func (r *repo) fetch(ref string) error {
	_, err := r.run(nil, "fetch", "--quiet", "--no-tags", "--depth", "1", "--", r.url, ref)
	return err
}

// resolve fetches a tag, branch or commit and returns its commit.
func (r *repo) resolve(ref string) (string, error) {
	if commitID.MatchString(ref) && r.has(ref) {
		return ref, nil
	}
	if err := r.fetch(ref); err != nil {
		return "", err
	}
	out, err := r.run(nil, "rev-parse", "--verify", "--quiet", "FETCH_HEAD^{commit}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// keep names a commit with a ref so that git's housekeeping never drops it from the cache.
func (r *repo) keep(commit string) {
	r.run(nil, "update-ref", "refs/mozaik/"+commit, commit)
}

// tree reads the files of dir at commit, exactly as committed (no attributes or filters).
func (r *repo) tree(s selection, commit, dir string) (map[string][]byte, error) {
	out, err := r.run(nil, "ls-tree", "-r", "-z", "--full-tree", commit)
	if err != nil {
		return nil, s.fail("%v", err)
	}
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}
	type blob struct{ name, id string }
	var blobs []blob
	for _, line := range strings.Split(string(out), "\x00") {
		meta, name, ok := strings.Cut(line, "\t")
		if !ok || !strings.HasPrefix(name, prefix) {
			continue
		}
		rel := strings.TrimPrefix(name, prefix)
		if skipped(rel) {
			continue
		}
		fields := strings.Fields(meta)
		if len(fields) != 3 {
			continue
		}
		switch fields[0] {
		case "120000":
			return nil, s.fail("%s is a symbolic link in %s at %s; symbolic links are not supported in module sources", rel, r.url, commit)
		case "160000":
			return nil, s.fail("%s is a git submodule in %s at %s; submodules are not supported in module sources", rel, r.url, commit)
		}
		if fields[1] == "blob" {
			blobs = append(blobs, blob{rel, fields[2]})
		}
	}
	if len(blobs) == 0 {
		return nil, s.fail("%s holds no files in %s at %s", show(dir), r.url, commit)
	}
	var ids bytes.Buffer
	for _, b := range blobs {
		ids.WriteString(b.id + "\n")
	}
	out, err = r.run(&ids, "cat-file", "--batch")
	if err != nil {
		return nil, s.fail("%v", err)
	}
	reader := bufio.NewReader(bytes.NewReader(out))
	tree := map[string][]byte{}
	for _, b := range blobs {
		header, err := reader.ReadString('\n')
		if err != nil {
			return nil, s.fail("reading %s: %v", b.name, err)
		}
		fields := strings.Fields(header)
		if len(fields) != 3 || fields[0] != b.id || fields[1] != "blob" {
			return nil, s.fail("reading %s: unexpected git output %q", b.name, strings.TrimSpace(header))
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil {
			return nil, s.fail("reading %s: %v", b.name, err)
		}
		data := make([]byte, size)
		if _, err := io.ReadFull(reader, data); err != nil {
			return nil, s.fail("reading %s: %v", b.name, err)
		}
		reader.ReadByte() // the newline after the content
		tree[b.name] = data
	}
	return tree, nil
}

// skipped reports whether a path has a part no package sends (hidden, build, dependencies).
func skipped(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if pkg.Skipped(part) {
			return true
		}
	}
	return false
}
