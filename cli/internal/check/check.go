// Package check is the local package check: structure, the contracts' JSON schemas, and app
// bundles against the sandbox they run in.
//
// It needs no account or network. It is not the platform's validation: module composition,
// process models, cross-references and generated documents are checked only by the tenant
// (`mozaik validate` does both when a tenant is connected).
package check

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dlclark/regexp2"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/pkg"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Issue is one problem in one file. Path is a JSON pointer into the file, empty for
// problems with the file itself; Keyword is the schema keyword that failed. A warning is
// something the tenant accepts but that will not work as written; only errors fail the check.
type Issue struct {
	File     string `json:"file"`
	Path     string `json:"path"`
	Keyword  string `json:"keyword,omitempty"`
	Message  string `json:"message"`
	Severity string `json:"severity,omitempty"` // "warning", or empty for an error
}

// Errors counts the issues that are not warnings.
func Errors(issues []Issue) int {
	n := 0
	for _, issue := range issues {
		if issue.Severity != Warning {
			n++
		}
	}
	return n
}

const Warning = "warning"

// Contracts holds the schemas of a contracts folder: schema/**/*.schema.json,
// schema/definition-sources.json and module-schemas.json.
type Contracts struct {
	schemas  map[string]any
	compiler *jsonschema.Compiler
	compiled map[string]*jsonschema.Schema
	copies   map[string]*jsonschema.Schema
	mu       sync.Mutex
	catalog  map[string]source
	mappings map[string]string
	catalogs *Catalogs // optional: warn about unknown actions and tools
}

type source struct {
	Collections map[string]struct {
		Directory string `json:"directory"`
		Schema    string `json:"schema"`
	} `json:"collections"`
	SettingsSchema string   `json:"settingsSchema"`
	order          []string // of the collections, as the catalog lists them
}

const base = "https://contracts.mozaik.invalid/schema/"

// Load reads the contracts from a folder (an fs.FS rooted at it).
func Load(contracts fs.FS) (*Contracts, error) {
	c := &Contracts{schemas: map[string]any{}, compiled: map[string]*jsonschema.Schema{}, copies: map[string]*jsonschema.Schema{}}
	c.compiler = newCompiler()
	err := fs.WalkDir(contracts, "schema", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(name, ".schema.json") {
			return err
		}
		data, err := fs.ReadFile(contracts, name)
		if err != nil {
			return err
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("contract schema %s: %w", name, err)
		}
		// Every contract schema is checked as draft 2020-12, whatever it declares.
		if object, ok := doc.(map[string]any); ok {
			delete(object, "$schema")
		}
		key := strings.TrimPrefix(name, "schema/")
		c.schemas[key] = doc
		return c.compiler.AddResource(base+key, doc)
	})
	if err != nil {
		return nil, err
	}
	if err := readJSON(contracts, "schema/definition-sources.json", &c.catalog); err != nil {
		return nil, err
	}
	if data, err := fs.ReadFile(contracts, "schema/definition-sources.json"); err == nil {
		if catalog, err := ojson.ParseObject(data); err == nil {
			for _, key := range catalog.Keys {
				if entry := catalog.Object(key); entry != nil && entry.Object("collections") != nil {
					spec := c.catalog[key]
					spec.order = entry.Object("collections").Keys
					c.catalog[key] = spec
				}
			}
		}
	}
	if err := readJSON(contracts, "module-schemas.json", &c.mappings); err != nil {
		return nil, err
	}
	return c, nil
}

func readJSON(f fs.FS, name string, target any) error {
	data, err := fs.ReadFile(f, name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func (c *Contracts) schema(name string) (*jsonschema.Schema, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.compiled[name]; ok {
		return s, nil
	}
	if _, ok := c.schemas[name]; !ok {
		return nil, fmt.Errorf("the contracts have no schema %s", name)
	}
	s, err := c.compiler.Compile(base + name)
	if err != nil {
		return nil, fmt.Errorf("contract schema %s: %w", name, err)
	}
	c.compiled[name] = s
	return s, nil
}

// Validate checks one JSON value against a contract schema and returns its issues, with
// File left empty, ordered by location.
func (c *Contracts) Validate(name string, value any) ([]Issue, error) {
	s, err := c.schema(name)
	if err != nil {
		return nil, err
	}
	var issues []Issue
	var ve *jsonschema.ValidationError
	if err := s.Validate(value); errors.As(err, &ve) {
		f := flattener{c: c, value: value}
		f.flatten(ve, &issues, true)
	} else if err != nil {
		return nil, err
	}
	sort.SliceStable(issues, func(i, j int) bool { return less(issues[i].Path, issues[j].Path) })
	return issues, nil
}

var printer = message.NewPrinter(language.English)

// flatten reports one issue per failing keyword, like Python's jsonschema iter_errors:
// $ref, allOf and nested schemas pass their failures through, while anyOf, oneOf, not,
// contains and propertyNames fail once where they stand.
type flattener struct {
	c     *Contracts
	value any
}

// With full false, a stopped schema reports only the keyword where it stopped (enough to
// describe an alternative of anyOf or oneOf).
func (f flattener) flatten(e *jsonschema.ValidationError, out *[]Issue, full bool) {
	at := pointer(e.InstanceLocation)
	switch k := e.ErrorKind.(type) {
	case *kind.Schema, *kind.Group, *kind.Reference, *kind.AllOf:
		for _, cause := range e.Causes {
			f.flatten(cause, out, full)
		}
	case *kind.AnyOf:
		*out = append(*out, Issue{Path: at, Keyword: "anyOf", Message: "does not match any of the allowed forms" + f.closest(e)})
	case *kind.Not:
		*out = append(*out, Issue{Path: at, Keyword: "not", Message: "matches a form that is not allowed here"})
	case *kind.Type, *kind.Const, *kind.Enum, *kind.Format:
		if full {
			f.rest(e, out)
			return
		}
		*out = append(*out, Issue{Path: at, Keyword: e.ErrorKind.KeywordPath()[0], Message: e.ErrorKind.LocalizedString(printer)})
	case *kind.OneOf:
		message := "does not match exactly one of the allowed forms" + f.closest(e)
		if len(k.Subschemas) == 2 {
			message = fmt.Sprintf("matches more than one of the allowed forms (%d and %d)", k.Subschemas[0], k.Subschemas[1])
		}
		*out = append(*out, Issue{Path: at, Keyword: "oneOf", Message: message})
	case *kind.Required:
		for _, name := range k.Missing {
			*out = append(*out, Issue{Path: at, Keyword: "required", Message: fmt.Sprintf("missing property %q", name)})
		}
	default:
		keyword := ""
		if path := e.ErrorKind.KeywordPath(); len(path) > 0 {
			keyword = path[0]
		}
		*out = append(*out, Issue{Path: at, Keyword: keyword, Message: e.ErrorKind.LocalizedString(printer)})
	}
}

// closest names the failures of the alternative that got furthest, which is usually the
// one the author meant.
func (f flattener) closest(e *jsonschema.ValidationError) string {
	var best []Issue
	for _, cause := range e.Causes {
		var issues []Issue
		f.flatten(cause, &issues, false)
		if best == nil || len(issues) < len(best) {
			best = issues
		}
	}
	if len(best) == 0 {
		return ""
	}
	first := best[0]
	at := ""
	if first.Path != pointer(e.InstanceLocation) {
		at = " at " + first.Path
	}
	return " (closest: " + first.Message + at + ")"
}

// The validator stops at the first of these keywords that fails; the reference check
// evaluates every keyword of a schema.
var stopping = []string{"type", "const", "enum", "format"}

// rest reports, for a schema where the validator stopped, each of the stopping keywords
// that fails and what the remaining keywords say: it validates the value against each of
// them alone, then against a copy of the schema without them.
func (f flattener) rest(e *jsonschema.ValidationError, out *[]Issue) {
	name, fragment, _ := strings.Cut(strings.TrimPrefix(e.SchemaURL, base), "#")
	node, ok := walk(f.c.schemas[name], strings.Split(strings.TrimPrefix(fragment, "/"), "/"), true)
	schema, _ := node.(map[string]any)
	value, found := walk(f.value, e.InstanceLocation, false)
	if !ok || schema == nil || !found {
		f.flatten(e, out, false)
		return
	}
	at := pointer(e.InstanceLocation)
	for _, keyword := range stopping {
		if want, has := schema[keyword]; has {
			alone, err := f.c.compiledCopy("keyword", map[string]any{keyword: want}, "")
			if err != nil {
				continue
			}
			var ve *jsonschema.ValidationError
			if errors.As(alone.Validate(value), &ve) {
				var issues []Issue
				f.flatten(ve, &issues, false)
				for _, issue := range issues {
					issue.Path = at
					*out = append(*out, issue)
				}
			}
		}
	}
	doc := clone(f.c.schemas[name])
	trimmed, _ := walk(doc, strings.Split(strings.TrimPrefix(fragment, "/"), "/"), true)
	for _, keyword := range stopping {
		delete(trimmed.(map[string]any), keyword)
	}
	if root, ok := doc.(map[string]any); ok {
		delete(root, "$id") // the copy is its own resource; contract refs are all local
	}
	remaining, err := f.c.compiledCopy(name, doc, fragment)
	if err != nil {
		return
	}
	var ve *jsonschema.ValidationError
	if errors.As(remaining.Validate(value), &ve) {
		var more []Issue
		flattener{c: f.c, value: value}.flatten(ve, &more, true)
		for _, issue := range more {
			if at != "/" {
				issue.Path = strings.TrimSuffix(at+issue.Path, "/")
			}
			*out = append(*out, issue)
		}
	}
}

// compiledCopy compiles a derived schema document once.
func (c *Contracts) compiledCopy(name string, doc any, fragment string) (*jsonschema.Schema, error) {
	text, _ := json.Marshal(doc)
	key := name + "#" + fragment + " " + string(text)
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.copies[key]; ok {
		return s, nil
	}
	compiler := newCompiler()
	url := fmt.Sprintf("%scopy/%d/%s", base, len(c.copies), name)
	if err := compiler.AddResource(url, doc); err != nil {
		return nil, err
	}
	s, err := compiler.Compile(url + "#" + fragment)
	if err != nil {
		return nil, err
	}
	c.copies[key] = s
	return s, nil
}

func newCompiler() *jsonschema.Compiler {
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.AssertFormat()
	compiler.UseRegexpEngine(regexpEngine)
	for _, f := range formats {
		compiler.RegisterFormat(f)
	}
	return compiler
}

func clone(v any) any {
	switch x := v.(type) {
	case map[string]any:
		y := make(map[string]any, len(x))
		for k, w := range x {
			y[k] = clone(w)
		}
		return y
	case []any:
		y := make([]any, len(x))
		for i, w := range x {
			y[i] = clone(w)
		}
		return y
	}
	return v
}

// walk follows JSON pointer tokens (escaped when escaped is true) into a value.
func walk(v any, tokens []string, escaped bool) (any, bool) {
	for _, t := range tokens {
		if t == "" && escaped {
			continue
		}
		if escaped {
			t = strings.ReplaceAll(strings.ReplaceAll(t, "~1", "/"), "~0", "~")
		}
		switch x := v.(type) {
		case map[string]any:
			next, ok := x[t]
			if !ok {
				return nil, false
			}
			v = next
		case []any:
			i, err := strconv.Atoi(t)
			if err != nil || i < 0 || i >= len(x) {
				return nil, false
			}
			v = x[i]
		default:
			return nil, false
		}
	}
	return v, true
}

func equal(a, b any) bool {
	if x, ok := a.(json.Number); ok {
		y, ok := b.(json.Number)
		if !ok {
			return false
		}
		m, errM := x.Float64()
		n, errN := y.Float64()
		return errM == nil && errN == nil && m == n
	}
	switch x := a.(type) {
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !equal(x[i], y[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k, v := range x {
			if w, ok := y[k]; !ok || !equal(v, w) {
				return false
			}
		}
		return true
	}
	return a == b
}

func pointer(tokens []string) string {
	var b strings.Builder
	for _, t := range tokens {
		b.WriteByte('/')
		b.WriteString(t)
	}
	if b.Len() == 0 {
		return "/"
	}
	return b.String()
}

// less orders JSON pointers token by token, array indexes numerically.
func less(a, b string) bool {
	x, y := strings.Split(a, "/")[1:], strings.Split(b, "/")[1:]
	if a == "/" {
		x = nil
	}
	if b == "/" {
		y = nil
	}
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] == y[i] {
			continue
		}
		m, errM := strconv.Atoi(x[i])
		n, errN := strconv.Atoi(y[i])
		if errM == nil && errN == nil {
			return m < n
		}
		return x[i] < y[i]
	}
	return len(x) < len(y)
}

// Package checks a package folder: the package manifest, each module manifest and every
// definition file the module declares.
func (c *Contracts) Package(dir string) ([]Issue, error) {
	report, err := c.Inspect(dir)
	return report.Issues, err
}

// Dataset is a dataset a package declares: its definition key, the name the tenant knows it by
// and its tables.
type Dataset struct {
	Key, Name string
	Tables    []string
}

// Report is what checking a package found, and what it declares that commands outside the
// package (mozaik seed) refer to.
type Report struct {
	Issues   []Issue
	Datasets []Dataset
	// Keys seeded documents name: document types, dossier types and taxonomy nodes, each as
	// written and, in a module with a namespace, qualified with it.
	DocumentTypes, DossierTypes, TaxonomyNodes map[string]bool
}

// Inspect checks a package folder, as Package does, and lists the datasets it declares.
func (c *Contracts) Inspect(dir string) (Report, error) {
	root, err := resolve(dir)
	if err != nil {
		return Report{}, err
	}
	r := &run{c: c, root: root}
	manifest, err := r.validate(filepath.Join(root, "package-manifest.json"), "tenant-configuration-package.schema.json")
	if err != nil {
		return Report{}, err
	}
	m, _ := manifest.(map[string]any)
	modules, _ := m["modules"].([]any)
	var folders []string
	for _, item := range modules {
		module, _ := item.(map[string]any)
		relative, ok := module["path"].(string)
		if !ok {
			continue
		}
		folder := r.inside(root, relative)
		if folder == "" {
			continue
		}
		folders = append(folders, folder)
		r.namespace, _ = module["namespace"].(string)
		r.definitionNamespace = ""
		r.checkProcessActions(folder)
		r.checkModels(folder)
		moduleManifest, err := r.validate(filepath.Join(folder, "manifest.json"), "tenant-configuration-module.schema.json")
		if err != nil {
			return Report{}, err
		}
		mm, _ := moduleManifest.(map[string]any)
		definitions, _ := mm["definitions"].(map[string]any)
		r.checkPin(folder, module, mm)
		if ns, ok := mm["definitionNamespace"].(string); ok && ns != "" {
			r.namespace = ns
			r.definitionNamespace = ns
		}
		if _, namespaced := mm["definitionNamespace"].(string); namespaced && definitions["authorization"] != nil {
			r.add(filepath.Join(folder, "manifest.json"), "/definitions/authorization", "namespace",
				"authorization cannot be in a module with a definitionNamespace; the tenant refuses it (namespace.module.unsupported): put it in a module without one")
		}
		for _, key := range order(filepath.Join(folder, "manifest.json"), "definitions", definitions) {
			relative, ok := definitions[key].(string)
			if !ok {
				continue
			}
			if err := r.definition(folder, key, relative); err != nil {
				return Report{}, err
			}
		}
	}
	r.checkFeeds()
	r.checkQueryCalls()
	r.checkEntitySeeds()
	r.checkTenantRules()
	settings, _ := m["tenantSettings"].(string)
	if err := r.stray(folders, settings); err != nil {
		return Report{}, err
	}
	return Report{Issues: r.issues, Datasets: r.datasets,
		DocumentTypes: r.keys["documentTypes"], DossierTypes: r.keys["dossierTypes"], TaxonomyNodes: r.keys["taxonomy"]}, nil
}

// checkPins counts a space navigation's personal-shortcuts nodes: the tenant needs exactly one,
// and its error names neither the space nor its file.
func (r *run) checkPins(file string, value any) {
	space, _ := value.(map[string]any)
	navigation, ok := space["navigation"].(map[string]any)
	if !ok {
		return
	}
	var count func(nodes []any) int
	count = func(nodes []any) int {
		n := 0
		for _, item := range nodes {
			node, _ := item.(map[string]any)
			if node["kind"] == "pins" {
				n++
			}
			children, _ := node["children"].([]any)
			n += count(children)
		}
		return n
	}
	items, _ := navigation["items"].([]any)
	if pins := count(items); pins != 1 {
		r.add(file, "/navigation/items", "navigation", fmt.Sprintf("a space navigation needs exactly one {\"id\": \"pins\", \"kind\": \"pins\"} item (personal shortcuts), found %d; the tenant refuses it (Navigation requires exactly one personal-shortcuts area)", pins))
	}
}

// checkPin compares a module with its selection in the package manifest, as the tenant's composer
// does before anything else: a mismatch fails the whole package with one terse error.
func (r *run) checkPin(folder string, selection, module map[string]any) {
	file := filepath.Join(folder, "manifest.json")
	meta, _ := module["metadata"].(map[string]any)
	key, _ := selection["key"].(string)
	if own, _ := meta["key"].(string); key != own {
		r.add(file, "/metadata/key", "composition", fmt.Sprintf("the module key %q differs from its selection %q in package-manifest.json; the tenant refuses the package (Module key/version does not match its pin)", own, key))
	}
	if pin, pinned := selection["version"].(string); pinned {
		if own, _ := meta["version"].(string); own != pin {
			r.add(file, "/metadata/version", "composition", fmt.Sprintf("package-manifest.json pins %s at version %s but the module says %q: set metadata.version to %s, or drop the version from the selection; the tenant refuses the package (Module key/version does not match its pin)", key, pin, own, pin))
		}
	}
	namespace, _ := selection["namespace"].(string)
	if own, ok := module["definitionNamespace"].(string); ok && own != namespace {
		r.add(file, "/definitionNamespace", "composition", fmt.Sprintf("definitionNamespace %q differs from the module's namespace %q in package-manifest.json; the tenant refuses the package", own, namespace))
	}
}

// The files the tenant accepts outside the selected modules, as its composer does: package
// metadata and settings, and authoring instructions. Hidden files and folders are ignored.
var rootFiles = []string{"package-manifest.json", "checksums.sha256", "composition-lock.json",
	"AGENTS.md", "AGENTS.override.md", "AGENT.md"}

// stray reports every file outside the selected modules that the tenant would refuse.
func (r *run) stray(folders []string, settings string) error {
	allowed := map[string]bool{}
	for _, name := range rootFiles {
		allowed[filepath.Join(r.root, name)] = true
	}
	if settings != "" {
		allowed[filepath.Join(r.root, filepath.FromSlash(settings))] = true
	}
	var selected []string
	for _, folder := range folders {
		if rel, err := filepath.Rel(r.root, folder); err == nil {
			selected = append(selected, filepath.ToSlash(rel)+"/")
		}
	}
	// Only the files mozaik push sends: the same rules as pkg.SourceArchive.
	return filepath.WalkDir(r.root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == r.root {
			return nil
		}
		if pkg.Skipped(entry.Name()) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			for _, folder := range folders {
				if path == folder {
					return filepath.SkipDir
				}
			}
			return nil
		}
		rel, _ := filepath.Rel(r.root, path)
		name := filepath.ToSlash(rel)
		if !entry.Type().IsRegular() || pkg.Generated[name] || !pkg.Selected(name, selected) {
			return nil
		}
		if !allowed[path] {
			r.add(path, "", "composition", "the file is outside every selected module; the tenant refuses it (move it into a module, or name authoring notes AGENTS.md)")
		}
		return nil
	})
}

type run struct {
	c           *Contracts
	root        string
	issues      []Issue
	connections map[string]string // integration connection key -> providerType
	feeds       []feedRef
	// Dataset definition key -> runtime name, and the app query calls checked against them.
	datasetNames map[string]string
	datasets     []Dataset
	queryCalls   []queryCall
	// Schedules that run a dataset feed.
	feedSchedules []feedSchedule
	// The module being read, and the entity types and seeds checked against each other.
	namespace string
	// The module manifest's definitionNamespace: the one its identities must be qualified with.
	definitionNamespace string
	entityTypes         map[string]map[string]entityAttribute
	entitySeeds         []seedRef
	// What the tenant rules that span the package need (tenantrules.go).
	connectionKeys    map[string]bool
	outbound          []outboundRef
	taskDefinitions   []definitionRef
	routed, fallbacks map[string]bool
	// Keys of documentTypes, dossierTypes and taxonomy definitions, for seeded documents.
	keys map[string]map[string]bool
}

func (r *run) definition(folder, key, relative string) error {
	target := r.inside(folder, relative)
	if target == "" {
		return nil
	}
	info, statErr := os.Stat(target)
	spec, known := r.c.catalog[key]
	if statErr == nil && info.IsDir() && !holdsFiles(target) {
		r.add(target, "", "", "Definition source is an empty folder: "+key+"; the package carries files only, so the tenant finds no source (add a definition or remove the entry)")
		return nil
	}
	switch {
	case statErr == nil && info.IsDir() && known:
		if key == "translations" {
			r.checkTranslationKeys(target)
		}
		for _, name := range spec.order {
			collection := spec.Collections[name]
			for _, item := range jsonFiles(filepath.Join(target, filepath.FromSlash(collection.Directory))) {
				if filepath.Base(item) == "settings.json" {
					continue
				}
				value, err := r.validate(item, collection.Schema)
				if err != nil {
					return err
				}
				if key == "secrets" && value != nil {
					s, _ := value.(map[string]any)
					for _, field := range []string{"name", "type"} {
						if v, _ := s[field].(string); strings.TrimSpace(v) == "" {
							r.add(item, "/"+field, "secrets."+field+".missing", "a secret declaration needs "+field+
								": the tenant refuses a declaration without name and type")
						}
					}
				}
				if value != nil {
					r.tenantRules(key, name, item, value)
				}
				if key == "apps" && name == "apps" && value != nil {
					r.appBundle(folder, value)
				}
				if key == "integrations" && name == "connections" && value != nil {
					r.collectConnection(value)
				}
				if key == "datasets" && name == "datasets" && value != nil {
					r.collectFeeds(item, value)
					r.collectDataset(value)
				}
				if key == "schedules" && name == "schedules" && value != nil {
					r.collectSchedule(item, value)
					s, _ := value.(map[string]any)
					action, _ := s["action"].(map[string]any)
					actionKey, _ := action["actionKey"].(string)
					r.checkActionKey(item, "/action/actionKey", actionKey)
				}
				if key == "entityTypes" && value != nil {
					r.collectEntityType(value)
				}
				if (key == "documentTypes" || key == "dossierTypes" || key == "taxonomy") && value != nil {
					r.collectKey(key, value)
				}
				if key == "spaces" && value != nil {
					r.checkPins(item, value)
				}
				if key == "entitySeeds" && name == "entities" && value != nil {
					r.collectEntitySeed(item, value)
				}
				if key != "services" && value != nil {
					r.checkIcons(item, "", value)
				}
				if key == "agents" && name == "agents" && value != nil {
					agent, _ := value.(map[string]any)
					r.checkTools(item, agent)
				}
			}
		}
		settings := filepath.Join(target, "settings.json")
		if s, err := os.Stat(settings); spec.SettingsSchema != "" && err == nil && s.Mode().IsRegular() {
			if _, err := r.validate(settings, spec.SettingsSchema); err != nil {
				return err
			}
		} else if spec.SettingsSchema != "" && errors.Is(err, fs.ErrNotExist) {
			// The tenant reads a missing settings document as {} and reports it at the folder.
			issues, err := r.c.Validate(spec.SettingsSchema, map[string]any{})
			if err != nil {
				return err
			}
			for _, issue := range issues {
				issue.File = r.name(target)
				r.issues = append(r.issues, issue)
			}
		}
	case r.c.mappings[key] != "":
		if _, err := r.validate(target, r.c.mappings[key]); err != nil {
			return err
		}
	case errors.Is(statErr, fs.ErrNotExist):
		r.add(target, "", "", "Definition source is missing: "+key)
	}
	// Other keys passed the module schema (legacy aliases among them); the tenant checks
	// their content.
	return nil
}

// checkTranslationKeys reports keys the tenant refuses: every key starts with catalog. or system.
func (r *run) checkTranslationKeys(dir string) {
	files, _ := filepath.Glob(filepath.Join(dir, "*.properties"))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for _, key := range propertyKeys(string(data)) {
			if !strings.HasPrefix(key, "catalog.") && !strings.HasPrefix(key, "system.") {
				r.add(file, "/"+key, "translations", "Translation key must start with catalog. or system.: "+key)
			}
		}
	}
}

// propertyKeys lists the keys of a Java properties file: comments and continuation lines skipped,
// a key ends at the first unescaped '=', ':' or blank.
func propertyKeys(text string) []string {
	var keys []string
	continued := false
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimLeft(line, " \t\f")
		comment := trimmed != "" && (trimmed[0] == '#' || trimmed[0] == '!')
		wasContinued := continued
		continued = !comment && strings.HasSuffix(trimmed, "\\") && (len(trimmed)-len(strings.TrimRight(trimmed, "\\")))%2 == 1
		if wasContinued || trimmed == "" || comment {
			continue
		}
		var key strings.Builder
		for i := 0; i < len(trimmed); i++ {
			c := trimmed[i]
			if c == '\\' && i+1 < len(trimmed) {
				i++
				key.WriteByte(trimmed[i])
				continue
			}
			if c == '=' || c == ':' || c == ' ' || c == '\t' || c == '\f' {
				break
			}
			key.WriteByte(c)
		}
		keys = append(keys, key.String())
	}
	return keys
}

// holdsFiles reports whether a folder has a file the package sends (hidden ones are not sent).
func holdsFiles(dir string) bool {
	found := false
	filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || found {
			return filepath.SkipAll
		}
		if path != dir && pkg.Skipped(entry.Name()) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		found = entry.Type().IsRegular()
		return nil
	})
	return found
}

// order lists the keys of an object member of a JSON file in the file's order.
func order(file, member string, values map[string]any) []string {
	var keys []string
	if data, err := os.ReadFile(file); err == nil {
		if o, err := ojson.ParseObject(data); err == nil && o.Object(member) != nil {
			keys = o.Object(member).Keys
		}
	}
	if len(keys) != len(values) {
		keys = keys[:0]
		for key := range values {
			keys = append(keys, key)
		}
		sort.Strings(keys)
	}
	return keys
}

// jsonFiles lists *.json under a folder in path order, including folders so named (they
// are reported as such) and without following linked folders.
func jsonFiles(dir string) []string {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return nil
	}
	var found []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && p != dir && strings.HasSuffix(d.Name(), ".json") {
			found = append(found, p)
		}
		return nil
	})
	return found
}

func (r *run) name(file string) string {
	if rel, err := filepath.Rel(r.root, file); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel)
	}
	return file
}

func (r *run) add(file, at, keyword, message string) {
	r.issues = append(r.issues, Issue{File: r.name(file), Path: at, Keyword: keyword, Message: message})
}

func (r *run) read(file string) any {
	data, err := os.ReadFile(file)
	if err != nil {
		if info, statErr := os.Stat(file); statErr == nil && info.IsDir() {
			r.add(file, "", "", "Expected a file, found a folder")
		} else if errors.Is(err, fs.ErrNotExist) {
			r.add(file, "", "", "File is missing")
		} else {
			r.add(file, "", "", "Cannot read the file: "+err.Error())
		}
		return nil
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		r.add(file, "", "", "Invalid JSON: "+jsonError(data, err))
		return nil
	}
	return value
}

func (r *run) validate(file, schema string) (any, error) {
	value := r.read(file)
	if value == nil {
		return nil, nil
	}
	issues, err := r.c.Validate(schema, value)
	if err != nil {
		return nil, err
	}
	for _, issue := range issues {
		issue.File = r.name(file)
		r.issues = append(r.issues, issue)
	}
	return value, nil
}

// inside resolves a manifest path against its folder and reports a path leaving the
// package. It returns "" when the path is refused.
func (r *run) inside(base, relative string) string {
	var joined string
	if path.IsAbs(relative) || filepath.IsAbs(relative) {
		joined = filepath.FromSlash(relative)
	} else {
		joined = filepath.Join(base, filepath.FromSlash(relative))
	}
	target, err := resolve(joined)
	if err == nil {
		if rel, relErr := filepath.Rel(r.root, target); relErr == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel) {
			return target
		}
	}
	r.add(base, "", "", "Path leaves the package: "+relative)
	return ""
}

// resolve makes a path absolute and follows the links of its existing part.
func resolve(p string) (string, error) {
	p, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(p); err == nil {
		return real, nil
	}
	parent := filepath.Dir(p)
	if parent == p {
		return p, nil
	}
	real, err := resolve(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(real, filepath.Base(p)), nil
}

// jsonError names the line and column of a syntax error.
func jsonError(data []byte, err error) string {
	var syntax *json.SyntaxError
	offset := int64(-1)
	text := err.Error()
	switch {
	case errors.As(err, &syntax):
		offset = syntax.Offset
	case errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, io.EOF):
		text, offset = "the file ends before the JSON value is complete", int64(len(data))
	}
	if offset < 0 || offset > int64(len(data)) {
		return text
	}
	line := 1 + bytes.Count(data[:offset], []byte("\n"))
	column := offset - int64(bytes.LastIndexByte(data[:offset], '\n'))
	return fmt.Sprintf("%s (line %d column %d)", text, line, column)
}

// Regular expressions follow Python's syntax (lookaheads included), as the contracts do.
func regexpEngine(s string) (jsonschema.Regexp, error) {
	re, err := regexp2.Compile(s, regexp2.None)
	if err != nil {
		return nil, err
	}
	re.MatchTimeout = 2 * time.Second
	return pattern{re}, nil
}

type pattern struct{ *regexp2.Regexp }

func (p pattern) MatchString(s string) bool {
	ok, _ := p.Regexp.MatchString(s)
	return ok
}

// Formats are asserted as the Python reference check did: uuid, date and email (and ip
// addresses and regex) are checked; date-time, uri, hostname and the others are not.
var formats = func() []*jsonschema.Format {
	ignored := []string{"date-time", "time", "duration", "period", "hostname", "uri", "iri", "uri-reference",
		"iri-reference", "uri-template", "json-pointer", "relative-json-pointer", "semver"}
	list := []*jsonschema.Format{
		{Name: "uuid", Validate: validUUID},
		{Name: "date", Validate: validDate},
		{Name: "email", Validate: func(v any) error {
			if s, ok := v.(string); ok && !strings.Contains(s, "@") {
				return errors.New("is not an e-mail address")
			}
			return nil
		}},
	}
	for _, name := range ignored {
		list = append(list, &jsonschema.Format{Name: name, Validate: func(any) error { return nil }})
	}
	return list
}()

var hexDigits = regexp.MustCompile(`^[0-9a-fA-F]{32}$`)

func validUUID(v any) error {
	s, ok := v.(string)
	if !ok {
		return nil
	}
	h := strings.TrimPrefix(strings.TrimPrefix(s, "urn:"), "uuid:")
	h = strings.ReplaceAll(strings.Trim(h, "{}"), "-", "")
	if !hexDigits.MatchString(h) || len(s) < 24 {
		return errors.New("is not a UUID")
	}
	for _, i := range []int{8, 13, 18, 23} {
		if s[i] != '-' {
			return errors.New("is not a UUID")
		}
	}
	return nil
}

var datePattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)

func validDate(v any) error {
	s, ok := v.(string)
	if !ok {
		return nil
	}
	if !datePattern.MatchString(s) || strings.HasPrefix(s, "0000") {
		return errors.New("is not a date")
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return errors.New("is not a date")
	}
	return nil
}

func decode(data []byte) (any, error) { return jsonschema.UnmarshalJSON(bytes.NewReader(data)) }

// collectKey records a definition's key as written and qualified with the module's namespace.
func (r *run) collectKey(concept string, value any) {
	d, _ := value.(map[string]any)
	key, _ := d["key"].(string)
	if key == "" {
		return
	}
	if r.keys == nil {
		r.keys = map[string]map[string]bool{}
	}
	if r.keys[concept] == nil {
		r.keys[concept] = map[string]bool{}
	}
	r.keys[concept][key] = true
	if r.namespace != "" && !strings.HasPrefix(key, r.namespace+".") {
		r.keys[concept][r.namespace+"."+key] = true
	}
}
