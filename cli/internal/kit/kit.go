// Package kit is the devkit the CLI works from: its skill, docs and examples, and the contracts
// they were checked against.
//
// A released binary embeds it (staged into bundle/ by tools/release). MOZAIK_KIT names a
// folder of the same layout instead: an exported devkit repository, or a staged kit.
package kit

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
)

//go:embed all:bundle
var bundle embed.FS

// Documentation is what an authoring agent reads, installed under
// .mozaik-authoring/<kit>/authoring/.
var Documentation = []string{"skills", "docs", "catalogs", "examples", "evaluations", "fundamentals.md"}

type Kit struct {
	Docs      fs.FS // the devkit root: skills/, docs/, ...
	Contracts fs.FS // schema/, runtime/sdk/, module-schemas.json, contracts.json
}

// Shipped are the contract folders an installed kit keeps beside authoring/, at the same path
// as in the contracts: the JSON schemas and the Mozaik app SDK every app bundle copies.
var Shipped = []string{"schema/", "runtime/sdk/"}

type Identity struct {
	Version       string `json:"version"`
	ContentSha256 string `json:"contentSha256"`
}

// Current is MOZAIK_KIT when set, else the kit embedded in this binary.
func Current() (*Kit, error) {
	if dir := os.Getenv("MOZAIK_KIT"); dir != "" {
		return FromDir(dir)
	}
	root, err := fs.Sub(bundle, "bundle")
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(root, "contracts/contracts.json"); err != nil {
		return nil, errors.New("this build carries no kit; build it with tools/release, or set MOZAIK_KIT to a devkit folder")
	}
	contracts, _ := fs.Sub(root, "contracts")
	return &Kit{Docs: root, Contracts: contracts}, nil
}

// FromDir reads a kit folder: an exported devkit keeps its contracts in ./contracts; in a
// monorepo checkout (the devkit is <repo>/devkit) each part comes from the source that owns it.
func FromDir(dir string) (*Kit, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	contracts := filepath.Join(dir, "contracts")
	if info, err := os.Stat(filepath.Join(contracts, "schema")); err == nil && info.IsDir() {
		return &Kit{Docs: os.DirFS(dir), Contracts: os.DirFS(contracts)}, nil
	}
	repo := filepath.Dir(dir)
	for _, m := range Monorepo {
		if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(m.Source))); err != nil {
			return nil, errors.New("no contracts found beside the devkit at " + dir)
		}
	}
	return &Kit{Docs: os.DirFS(dir), Contracts: monorepoFS{os.DirFS(repo)}}, nil
}

// A Mount places a monorepo source at its path in the contracts layout.
type Mount struct{ Path, Source string }

// Monorepo is where a monorepo checkout keeps each part of the contracts layout, relative to
// the repository root.
var Monorepo = []Mount{
	{"schema", "core/mozaik-modules/mozaik-configuration-schema/src/main/resources/schema"},
	{"module-schemas.json", "core/mozaik-modules/mozaik-configuration-schema/src/main/resources/module-schemas.json"},
	{"runtime/sdk", "core/packages/app-sdk/src"},
}

// monorepoFS shows the monorepo sources under their contracts paths. A monorepo checkout has
// no contracts.json: the kit is identified once it is built (tools/release).
type monorepoFS struct{ repo fs.FS }

func (m monorepoFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	for _, mount := range Monorepo {
		if name == mount.Path {
			return m.repo.Open(mount.Source)
		}
		if rest, ok := strings.CutPrefix(name, mount.Path+"/"); ok {
			return m.repo.Open(mount.Source + "/" + rest)
		}
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// Identity is the contracts' version and digest, recorded in contracts.json.
func (k *Kit) Identity() (Identity, error) {
	var id Identity
	data, err := fs.ReadFile(k.Contracts, "contracts.json")
	if err != nil {
		return id, errors.New("the kit's contracts carry no contracts.json (a monorepo checkout: build the kit with tools/release)")
	}
	if err := json.Unmarshal(data, &id); err != nil {
		return id, fmt.Errorf("contracts.json: %w", err)
	}
	return id, nil
}

// DocumentationFiles is every documentation file as "authoring/<path>". An exported devkit
// links its docs relatively (../..) for the plugin; installed skills live elsewhere, so
// their links get back the {{KIT}} placeholder the installer fills in. Links to the shipped
// contract folders point at their copies beside authoring/.
func (k *Kit) DocumentationFiles() (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, name := range Documentation {
		info, err := fs.Stat(k.Docs, name)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			data, err := fs.ReadFile(k.Docs, name)
			if err != nil {
				return nil, err
			}
			if strings.HasSuffix(name, ".md") {
				data = relinkContracts(name, data)
			}
			files["authoring/"+name] = data
			continue
		}
		err = fs.WalkDir(k.Docs, name, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "__pycache__" {
					return fs.SkipDir
				}
				return nil
			}
			data, err := fs.ReadFile(k.Docs, p)
			if err != nil {
				return err
			}
			if name == "skills" {
				data = bytes.ReplaceAll(data, []byte("](../../"), []byte("]({{KIT}}/"))
			}
			if strings.HasSuffix(p, ".md") {
				data = relinkContracts(p, data)
			}
			files["authoring/"+p] = data
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

var markdownLink = regexp.MustCompile(`(\]\()([^)\s#]+)`)

// relinkContracts points a page's links into the shipped contract folders at their installed
// copies. In a monorepo checkout a page reaches them at their sources (Monorepo, from the devkit
// root ../<source>), in an exported devkit as contracts/; installed, the page is
// authoring/<p> and the folders sit beside authoring/ (schema/, runtime/sdk/).
func relinkContracts(p string, data []byte) []byte {
	return markdownLink.ReplaceAllFunc(data, func(link []byte) []byte {
		m := markdownLink.FindSubmatch(link)
		target := string(m[2])
		if strings.Contains(target, ":") {
			return link
		}
		resolved := path.Join(path.Dir(p), target)
		rest, ok := strings.CutPrefix(resolved, "contracts/")
		for _, mount := range Monorepo {
			if ok {
				break
			}
			if tail, found := strings.CutPrefix(resolved, "../"+mount.Source+"/"); found {
				rest, ok = mount.Path+"/"+tail, true
			}
		}
		if !ok || !shipped(rest) {
			return link
		}
		from := path.Dir("authoring/" + p)
		relative, err := filepath.Rel(filepath.FromSlash(from), filepath.FromSlash(rest))
		if err != nil {
			return link
		}
		return append(append([]byte{}, m[1]...), filepath.ToSlash(relative)...)
	})
}

func shipped(name string) bool {
	for _, folder := range Shipped {
		if strings.HasPrefix(name, folder) {
			return true
		}
	}
	return false
}

// SDK is the Mozaik app SDK, by its path in the contracts (runtime/sdk/mozaik-app-sdk.js). A kit
// built before the SDK shipped has none.
func (k *Kit) SDK() (map[string][]byte, error) {
	files := map[string][]byte{}
	if _, err := fs.Stat(k.Contracts, "runtime/sdk"); err != nil {
		return files, nil
	}
	err := fs.WalkDir(k.Contracts, "runtime/sdk", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(k.Contracts, p)
		files[p] = data
		return err
	})
	return files, err
}

// Schemas is every JSON file under the contracts' schema/, by its path there.
func (k *Kit) Schemas() (map[string][]byte, error) {
	files := map[string][]byte{}
	err := fs.WalkDir(k.Contracts, "schema", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".json") {
			return err
		}
		data, err := fs.ReadFile(k.Contracts, p)
		files[strings.TrimPrefix(p, "schema/")] = data
		return err
	})
	return files, err
}

// Digest identifies a set of files by their names and contents.
func Digest(files map[string][]byte) string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		sum := sha256.Sum256(files[n])
		h.Write([]byte(n))
		h.Write([]byte{0})
		h.Write(sum[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// InstallFiles is what the installer takes: the contracts identity, schemas and app SDK, the
// documentation and its identity.
func (k *Kit) InstallFiles() (map[string][]byte, error) {
	docs, err := k.DocumentationFiles()
	if err != nil {
		return nil, err
	}
	id, err := k.Identity()
	if err != nil {
		return nil, err
	}
	schemas, err := k.Schemas()
	if err != nil {
		return nil, err
	}
	sdk, err := k.SDK()
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for n, d := range schemas {
		files["schema/"+n] = d
	}
	for n, d := range sdk {
		files[n] = d
	}
	for n, d := range docs {
		files[n] = d
	}
	identity := ojson.O("version", id.Version, "contentSha256", id.ContentSha256)
	if files["authoring.json"], err = ojson.Indented(ojson.O("contentSha256", Digest(docs), "contracts", identity)); err != nil {
		return nil, err
	}
	files["contracts.json"], err = ojson.Indented(ojson.O("version", id.Version, "contentSha256", id.ContentSha256,
		"kit", ojson.O("version", id.Version)))
	return files, err
}
