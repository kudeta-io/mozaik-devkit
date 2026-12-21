// Command mozaik is the Mozaik configuration authoring CLI.
package main

import (
	"bufio"
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/check"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/install"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/kit"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/pkg"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/sources"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

//go:embed cli_version.json
var versionFile []byte

// releaseVersion is the platform release a build belongs to (x.y.z-main.N or a tag's x.y.z),
// set with -ldflags -X by the platform release; empty in devkit releases, which report the
// devkit version.
var releaseVersion string

func version() string {
	if releaseVersion != "" {
		return releaseVersion
	}
	var v struct{ Version string }
	json.Unmarshal(versionFile, &v)
	return v.Version
}

// usageError is a mistake on the command line: it prints the command's usage.
type usageError struct{ message string }

func (e usageError) Error() string { return e.message }

type app struct {
	out, err io.Writer
	in       io.Reader
	// interactive is true when a person can answer a confirmation question.
	interactive bool
	kit         func() (*kit.Kit, error)
	// tenant replaces the tenant client in tests.
	tenant func(apiURL, tenantID string) tenant.Activator
	// hidden reads a line typed in the terminal without showing it (a secret's value).
	hidden func() (string, error)
	// sourceCache holds fetched git module sources; the user cache folder when empty.
	sourceCache string
}

func main() {
	a := app{out: os.Stdout, err: os.Stderr, in: os.Stdin, kit: kit.Current,
		interactive: terminal(os.Stdin.Fd()),
		tenant:      func(u, t string) tenant.Activator { return tenant.HTTP{APIURL: u, Tenant: t} },
		hidden:      func() (string, error) { return readHidden(os.Stdin) }}
	if err := a.run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "mozaik: "+err.Error())
		var usage usageError
		if errors.As(err, &usage) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

const help = `Mozaik configuration authoring CLI

Usage: mozaik [--config NAME] <command> [options]

Commands:
  init DIRECTORY        Create a configuration project
  validate              Check the package locally, then validate it on the tenant
  tenant login|logout   Sign in to the tenant this project authors for
  status                Say whether this checkout is the active version, a stored one, or changed
  push                  Upload this checkout as a new version (never activates)
  seed [VERSION]        Create the organization a version seeds where the tenant lacks it
  dataset <command>     List, query and import the tenant's datasets
  documents import DIR  Create or update documents from a folder (migrations)
  secret <command>      List the tenant's secrets and set or remove their values
  members [TEXT]        List the tenant's members and their user ids
  sources update        Resolve git module sources again and rewrite mozaik.sources.lock.json
  sources assemble      Write the package as the tenant receives it, module sources copied in
  review [VERSION]      Show what activating a stored version would do
  activate [VERSION]    Activate a reviewed version, after confirmation
  kit install           Install the authoring skills and instructions for Claude Code

Run mozaik <command> --help for a command's options.
`

func (a app) run(args []string) error {
	config := ""
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		switch arg := args[0]; {
		case arg == "--version" || arg == "-V":
			fmt.Fprintln(a.out, "mozaik "+version())
			return nil
		case arg == "-h" || arg == "--help":
			fmt.Fprint(a.out, help)
			return nil
		case arg == "--config" && len(args) > 1:
			config, args = args[1], args[1:]
		case strings.HasPrefix(arg, "--config="):
			config = strings.TrimPrefix(arg, "--config=")
		default:
			return usageError{"unknown option " + arg + "\n\n" + help}
		}
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprint(a.err, help)
		return usageError{"a command is required"}
	}
	command, rest := args[0], args[1:]
	switch command {
	case "init":
		return a.initCommand(rest, config)
	case "validate":
		return a.validateCommand(rest, config)
	case "tenant":
		return a.tenantCommand(rest, config)
	case "status", "push":
		return a.statusOrPush(command, rest, config)
	case "review", "activate":
		return a.reviewOrActivate(command, rest, config)
	case "kit":
		return a.kitCommand(rest, config)
	case "seed":
		return a.seedCommand(rest, config)
	case "dataset":
		return a.datasetCommand(rest, config)
	case "documents":
		return a.documentsCommand(rest, config)
	case "secret", "secrets":
		return a.secretCommand(rest, config)
	case "members":
		return a.membersCommand(rest, config)
	case "sources":
		return a.sourcesCommand(rest, config)
	case "test", "run-script":
		return usageError{"`mozaik " + command + "` was removed in 0.3.0: project hooks no longer run"}
	case "help":
		fmt.Fprint(a.out, help)
		return nil
	}
	return usageError{"unknown command " + command + "\n\n" + help}
}

// flags parses options given before or after positional arguments, as people type them.
func flags(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, usageError{err.Error()}
		}
		args = fs.Args()
		if len(args) == 0 {
			return positional, nil
		}
		if args[0] == "--" {
			return append(positional, args[1:]...), nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}

// optionsOnly parses the options of a command that takes no positional argument: an argument is
// refused, never ignored, so a path typed after the command cannot pass for the one checked.
func optionsOnly(fs *flag.FlagSet, args []string, refusal string) error {
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return usageError{refusal + " (got " + strings.Join(positional, " ") + ")"}
	}
	return nil
}

func newFlags(name, usage string, a app) *flag.FlagSet {
	fs := flag.NewFlagSet("mozaik "+name, flag.ContinueOnError)
	fs.SetOutput(a.err)
	fs.Usage = func() {
		fmt.Fprintln(a.err, usage+"\n\nOptions:")
		// Options without a description are kept for compatibility or for the Studio.
		fs.VisitAll(func(f *flag.Flag) {
			if f.Usage != "" {
				fmt.Fprintf(a.err, "  --%-16s %s\n", f.Name, f.Usage)
			}
		})
	}
	return fs
}

// project is the configuration this command works on, from the nearest mozaik.json.
type project struct {
	root    string
	file    string
	doc     *ojson.Object
	name    string
	config  *ojson.Object
	pkg     string
	noticed bool
}

func findProject() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, "mozaik.json")
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no mozaik.json in this folder or above: run the command inside the project folder, or mozaik init to create one")
		}
		dir = parent
	}
}

// within resolves a project path and refuses one that leaves the project.
func within(root, value string) (string, error) {
	p := filepath.FromSlash(value)
	if !filepath.IsAbs(p) && !strings.HasPrefix(value, "/") {
		p = filepath.Join(root, p)
	}
	p, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	rel, err := filepath.Rel(root, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", errors.New("project paths must stay inside the project: " + value)
	}
	return p, nil
}

func (a app) loadProject(name string) (*project, error) {
	file, err := findProject()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	doc, err := ojson.ParseObject(data)
	if err != nil {
		return nil, fmt.Errorf("mozaik.json: %w", err)
	}
	if v, _ := doc.Get("schemaVersion"); fmt.Sprint(v) != "1" {
		return nil, errors.New("unsupported project schemaVersion")
	}
	configurations := doc.Object("configurations")
	if name == "" {
		name = doc.String("defaultConfiguration")
	}
	if configurations == nil || configurations.Object(name) == nil {
		return nil, errors.New("unknown configuration: " + name)
	}
	p := &project{root: filepath.Dir(file), file: file, doc: doc, name: name, config: configurations.Object(name)}
	packagePath := p.config.String("package")
	if packagePath == "" {
		return nil, errors.New("configuration " + name + " names no package")
	}
	if p.pkg, err = within(p.root, packagePath); err != nil {
		return nil, err
	}
	// Hooks ran project scripts with the CLI's Python until 0.3.0.
	for _, key := range configurations.Keys {
		if c := configurations.Object(key); c != nil {
			if hooks := c.Object("hooks"); hooks != nil && len(hooks.Keys) > 0 {
				fmt.Fprintln(a.err, "mozaik: hooks in mozaik.json are ignored since 0.3.0; seed through the platform APIs")
				break
			}
		}
	}
	return p, nil
}

func writeJSON(path string, value any) error {
	data, err := ojson.Indented(value)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (p *project) save() error { return writeJSON(p.file, p.doc) }

var (
	configName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	packageKey = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,127}$`)
	notKeyChar = regexp.MustCompile(`[^a-z0-9._-]`)
	uuidLike   = regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)
	// A tenant key as the platform allows it; the gateway maps it to the tenant id.
	tenantKeyLike = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,127}$`)
)

func (a app) initCommand(args []string, config string) error {
	fs := newFlags("init", "Usage: mozaik init DIRECTORY [--name KEY] [--add]\n\nCreate a configuration project.", a)
	name := fs.String("name", "", "Package identity")
	add := fs.Bool("add", false, "Add a configuration to an existing project")
	fs.String("template", "minimal", "Project template (minimal)")
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return usageError{"init takes one DIRECTORY"}
	}
	k, err := a.kit()
	if err != nil {
		return err
	}
	root, err := filepath.Abs(positional[0])
	if err != nil {
		return err
	}
	if config == "" {
		config = "default"
	}
	if !configName.MatchString(config) {
		return errors.New("configuration names use lowercase letters, digits, underscores and hyphens")
	}
	if entries, err := os.ReadDir(root); err == nil && len(entries) > 0 && !*add {
		return errors.New("destination is not empty; use --add to add a configuration to an existing project")
	}
	file := filepath.Join(root, "mozaik.json")
	doc := ojson.O("schemaVersion", 1, "defaultConfiguration", config, "configurations", ojson.NewObject())
	if *add {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if doc, err = ojson.ParseObject(data); err != nil {
			return fmt.Errorf("mozaik.json: %w", err)
		}
	}
	configurations, err := doc.Ensure("configurations")
	if err != nil {
		return err
	}
	if configurations.Object(config) != nil {
		return errors.New("configuration already exists: " + config)
	}
	destination := filepath.Join(root, "configurations", config)
	if _, err := os.Stat(destination); err == nil {
		return errors.New("configuration directory already exists")
	}
	key := *name
	if key == "" {
		key = notKeyChar.ReplaceAllString(strings.ToLower(filepath.Base(root)), "-")
	}
	if !packageKey.MatchString(key) {
		return errors.New("invalid package key; supply --name")
	}
	if *add {
		key += "-" + config
	}
	if err := writeJSON(filepath.Join(destination, "package-manifest.json"), ojson.O(
		"apiVersion", "mozaik.kudeta.io/tenant-configuration-package/v2",
		"kind", "TenantConfigurationPackage",
		"metadata", ojson.O("key", key, "version", "1.0.0", "name", key),
		"modules", []any{ojson.O("namespace", "base", "key", "base", "path", "modules/base")},
	)); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(destination, "modules/base/manifest.json"), ojson.O(
		"apiVersion", "mozaik.kudeta.io/tenant-configuration-module/v1",
		"kind", "TenantConfigurationModule",
		"metadata", ojson.O("key", "base", "name", "Base"),
		"definitionNamespace", "base",
		"role", "business-capability",
		"definitions", ojson.O("intakeProfiles", "src/intake-profiles"),
	)); err != nil {
		return err
	}
	// The starter names the pipeline uploads run, rather than leaving it implicit.
	if err := writeJSON(filepath.Join(destination, "modules/base/src/intake-profiles/default-intake.json"), ojson.O(
		"key", "base.default-intake",
		"label", "Document intake",
		"description", "Mozaik Default Pipeline: splits scanned batches, extracts text with OCR, "+
			"detects the language and tables, activates every upload and indexes it for full-text search. "+
			"It calls no AI model and creates no review tasks.",
		"isDefault", true,
		"orchestrationMode", "BPMN",
		"ingestionPipeline", ojson.O("preset", "default", "version", "1.0.0"),
	)); err != nil {
		return err
	}
	configurations.Set(config, ojson.O("package", "configurations/"+config))
	if err := writeJSON(file, doc); err != nil {
		return err
	}
	if !*add {
		if err := copySchemas(k, filepath.Join(root, ".mozaik/schemas")); err != nil {
			return err
		}
		if err := writeJSON(filepath.Join(root, ".vscode/settings.json"), ojson.O("json.schemas", []any{
			ojson.O("fileMatch", []any{"**/package-manifest.json"}, "url", "./.mozaik/schemas/tenant-configuration-package.schema.json"),
			ojson.O("fileMatch", []any{"**/modules/*/manifest.json"}, "url", "./.mozaik/schemas/tenant-configuration-module.schema.json"),
		})); err != nil {
			return err
		}
		files := map[string]string{
			".gitignore": ".local/\n.env\n.env.*\n",
			"README.md": "# " + key + "\n\nCreated with Mozaik CLI " + version() + ".\n\n```sh\n" +
				"mozaik validate                       # local check\n" +
				"mozaik tenant login --api-url <tenant API>   # asks which tenant if you have several\n" +
				"mozaik validate                       # local check, then the tenant's validation\n" +
				"mozaik push                           # store as a new version; never activates\n```\n\n" +
				"Commit configuration, project settings and schemas; never commit credentials.\n",
			"Makefile": "MOZAIK ?= mozaik\n.PHONY: validate\nvalidate:\n\t$(MOZAIK) $@\n",
		}
		for name, text := range files {
			if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
				return err
			}
		}
	}
	fmt.Fprintln(a.out, "Created configuration "+config+" in "+root)
	fmt.Fprintln(a.out, "Next: cd "+root+" && mozaik validate")
	return nil
}

func copySchemas(k *kit.Kit, target string) error {
	schemas, err := k.Schemas()
	if err != nil {
		return err
	}
	for name, data := range schemas {
		p := filepath.Join(target, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// syncSchemas keeps the editor schemas matched to the contracts this CLI checks against.
func (a app) syncSchemas(root string, k *kit.Kit) error {
	schemas, err := k.Schemas()
	if err != nil {
		return err
	}
	target := filepath.Join(root, ".mozaik/schemas")
	present := map[string][]byte{}
	filepath.WalkDir(target, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			rel, _ := filepath.Rel(target, p)
			present[filepath.ToSlash(rel)], _ = os.ReadFile(p)
		}
		return nil
	})
	if equalFiles(schemas, present) {
		return nil
	}
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	if err := copySchemas(k, target); err != nil {
		return err
	}
	fmt.Fprintln(a.err, "Updated editor schemas in .mozaik/schemas; commit them")
	return nil
}

func equalFiles(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for name, data := range a {
		if other, ok := b[name]; !ok || !bytes.Equal(data, other) {
			return false
		}
	}
	return true
}

func (a app) validateCommand(args []string, config string) error {
	fs := newFlags("validate", "Usage: mozaik validate [--local] [--verbose]\n\n"+
		"Check the package's structure and JSON schemas locally, then, when a tenant is connected,\n"+
		"validate it with the tenant's platform, which is authoritative. The local check needs no\n"+
		"account or network.", a)
	verbose := fs.Bool("verbose", false, "List every warning")
	local := fs.Bool("local", false, "Run only the local check")
	// Before 0.2.0 the tenant's validation needed --server; it is the default now.
	fs.Bool("server", false, "")
	if err := optionsOnly(fs, args, "validate takes no path: it checks the package of the configuration in mozaik.json; choose another configuration with mozaik --config NAME validate"); err != nil {
		return err
	}
	p, k, err := a.prepare(config)
	if err != nil {
		return err
	}
	return a.validate(p, k, *local, *verbose)
}

// prepare loads the project and the kit and refreshes the editor schemas.
func (a app) prepare(config string) (*project, *kit.Kit, error) {
	p, err := a.loadProject(config)
	if err != nil {
		return nil, nil, err
	}
	k, err := a.kit()
	if err != nil {
		return nil, nil, err
	}
	return p, k, a.syncSchemas(p.root, k)
}

// validate runs the local check first, and the tenant's validation when one is connected.
func (a app) validate(p *project, k *kit.Kit, local, verbose bool) error {
	contracts, err := check.Load(k.Contracts)
	if err != nil {
		return err
	}
	catalogs, err := check.LoadCatalogs(k.Docs)
	if err != nil {
		return err
	}
	assembled, err := a.assemble(p)
	if err != nil {
		return err
	}
	defer assembled.Close()
	report, err := contracts.WithCatalogs(catalogs).Inspect(assembled.Dir)
	if err != nil {
		return err
	}
	// The data the configuration seeds, which is not part of the package.
	_, _, seedIssues := p.seedCheck(report.Datasets)
	_, _, documentIssues := p.seedDocumentCheck(&report)
	issues := append(append(report.Issues, seedIssues...), documentIssues...)
	for _, issue := range issues {
		severity := "error"
		if issue.Severity == check.Warning {
			severity = "warning"
		}
		fmt.Fprintln(a.out, strings.ReplaceAll(severity+": "+assembled.Display(issue.File)+" "+issue.Path+" "+issue.Message, "  ", " "))
	}
	if n := check.Errors(issues); n > 0 {
		return fmt.Errorf("the local check found %d error(s)", n)
	}
	if warnings := len(issues); warnings > 0 {
		fmt.Fprintf(a.out, "Local check passed (structure and schemas) with %d warning(s): the tenant accepts these, but they will not work as written\n", warnings)
	} else {
		fmt.Fprintln(a.out, "Local check passed (structure and schemas; references between definitions are checked by the tenant)")
	}
	if local {
		return nil
	}
	if p.config.Object("tenant") == nil {
		fmt.Fprintln(a.out, "Not validated by a tenant: connect one with `mozaik tenant login --api-url "+
			"<tenant API>`; only the tenant checks composition, processes and references")
		return nil
	}
	client, err := a.connect(p, "", "")
	if err != nil {
		return err
	}
	source, err := pkg.SourceArchive(assembled.Dir)
	if err != nil {
		return err
	}
	result, err := client.Validate(source)
	if err != nil {
		return err
	}
	for i := range result.Issues {
		result.Issues[i].Path = assembled.Display(result.Issues[i].Path)
	}
	a.printIssues(result.Issues, verbose)
	if !result.Valid {
		fmt.Fprintln(a.out, "Not valid on the tenant")
		return errors.New("the tenant's validation found errors")
	}
	fmt.Fprintln(a.out, "Valid on the tenant")
	return nil
}

// assemble resolves the package's module sources (see internal/sources); a package without
// any is used as it is.
func (a app) assemble(p *project) (*sources.Assembly, error) {
	return sources.Assemble(p.pkg, sources.Options{Cache: a.sourceCache, Log: a.err})
}

// sourceArchive is the archive the tenant receives: the assembled package, never a source.
func (a app) sourceArchive(p *project) ([]byte, error) {
	assembled, err := a.assemble(p)
	if err != nil {
		return nil, err
	}
	defer assembled.Close()
	return pkg.SourceArchive(assembled.Dir)
}

func (a app) sourcesCommand(args []string, config string) error {
	if len(args) > 0 && args[0] == "assemble" {
		return a.sourcesAssemble(args[1:], config)
	}
	if len(args) == 0 || args[0] != "update" {
		return usageError{"usage: mozaik sources update [--key KEY] | mozaik sources assemble --out DIR [PACKAGE_DIR]"}
	}
	fs := newFlags("sources update", "Usage: mozaik sources update [--key KEY]\n\n"+
		"Fetch the ref of each module selection with a git source (or only --key) again, and record\n"+
		"its commit and content hash in mozaik.sources.lock.json next to package-manifest.json.\n"+
		"Other commands use the recorded commit, so a moved tag or branch changes nothing until\n"+
		"you update. Git runs as you: your SSH keys and credential helpers apply.", a)
	var keys []string
	fs.Func("key", "Update only this module selection (repeatable)", func(v string) error {
		keys = append(keys, v)
		return nil
	})
	positional, err := flags(fs, args[1:])
	if err != nil {
		return err
	}
	if len(positional) > 0 {
		return usageError{"sources update takes no arguments; name a selection with --key"}
	}
	p, err := a.loadProject(config)
	if err != nil {
		return err
	}
	assembled, err := sources.Assemble(p.pkg, sources.Options{Update: true, Keys: keys, Cache: a.sourceCache, Log: a.err})
	if err != nil {
		return err
	}
	defer assembled.Close()
	if len(assembled.Resolved) == 0 {
		fmt.Fprintln(a.out, "No git sources: local paths are read as they are, without a lock")
		return nil
	}
	for _, r := range assembled.Resolved {
		state := "unchanged"
		if r.Changed {
			state = "updated"
		}
		fmt.Fprintf(a.out, "%s: %s %s -> %s (%s)\n", r.Key, r.Git, r.Ref, r.Commit[:12], state)
	}
	return nil
}

// sourcesAssemble writes the files the tenant would receive (those validate and push send) to
// a new or empty folder, so that other validators see the package as the tenant does.
func (a app) sourcesAssemble(args []string, config string) error {
	fs := newFlags("sources assemble", "Usage: mozaik sources assemble --out DIR [PACKAGE_DIR]\n\n"+
		"Write the package exactly as validate and push send it: each module source copied to\n"+
		"modules/<key>, the selection naming that path, without hidden, build and dependency files\n"+
		"or the lock, with the checksums.sha256 the tenant receives. The package is this project's\n"+
		"(or --config's) unless PACKAGE_DIR names one. DIR must not exist or be empty. Sources are\n"+
		"checked and the lock is used and written as by validate.", a)
	out := fs.String("out", "", "Folder to write the package to; new or empty")
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if *out == "" || len(positional) > 1 {
		return usageError{"usage: mozaik sources assemble --out DIR [PACKAGE_DIR]"}
	}
	dir := ""
	if len(positional) == 1 {
		dir = positional[0]
	} else {
		p, err := a.loadProject(config)
		if err != nil {
			return err
		}
		dir = p.pkg
	}
	if info, err := os.Stat(filepath.Join(dir, "package-manifest.json")); err != nil || !info.Mode().IsRegular() {
		return errors.New(dir + " has no package-manifest.json")
	}
	target, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	source, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(source, target); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return errors.New("--out " + *out + " is inside the package folder; choose a folder outside it")
	}
	if info, err := os.Stat(target); err == nil {
		if !info.IsDir() {
			return errors.New("--out " + *out + " is a file; give a new or empty folder")
		}
		if entries, err := os.ReadDir(target); err != nil || len(entries) > 0 {
			return errors.New("--out " + *out + " is not empty; give a new or empty folder")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	assembled, err := sources.Assemble(dir, sources.Options{Cache: a.sourceCache, Log: a.err})
	if err != nil {
		return err
	}
	defer assembled.Close()
	files, err := pkg.SourceFiles(assembled.Dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		p := filepath.Join(target, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, f.Data, 0o644); err != nil {
			return err
		}
	}
	fmt.Fprintf(a.out, "Wrote %d files to %s\n", len(files), *out)
	return nil
}

func (a app) connect(p *project, apiURL, tenantID string) (tenant.Activator, error) {
	u, t, err := tenant.Connection(p.config.Object("tenant"), apiURL, tenantID)
	if err != nil {
		return nil, err
	}
	return a.tenant(u, t), nil
}

func (a app) tenantCommand(args []string, config string) error {
	if len(args) == 0 || (args[0] != "login" && args[0] != "logout") {
		return usageError{"usage: mozaik tenant login|logout [--api-url URL] [--tenant ID|KEY]"}
	}
	sub := args[0]
	usage := "Usage: mozaik tenant " + sub + " [--api-url URL] [--tenant ID|KEY]"
	if sub == "login" {
		usage = "Usage: mozaik tenant login [--api-url URL] [--tenant ID|KEY] [--no-browser]\n" +
			"       mozaik tenant login --username EMAIL --password-stdin [--api-url URL] [--tenant ID|KEY]\n\n" +
			"Sign in through your browser, then act on one of your tenants: the only one, the one\n" +
			"this project already uses, the one --tenant names (its key or id), or the one you pick.\n" +
			"For automation, --username with --password-stdin signs in without a browser: the password\n" +
			"is read from standard input, through the identity provider's automation client."
	}
	fs := newFlags("tenant "+sub, usage, a)
	apiURL := fs.String("api-url", "", "Tenant API base, e.g. https://api.example.com/api/v1")
	tenantID := fs.String("tenant", "", "Tenant key or id; by default the project's tenant, or ask")
	noBrowser, passwordStdin := false, false
	username, clientID := "", ""
	if sub == "login" {
		fs.BoolVar(&noBrowser, "no-browser", false, "Print the sign-in URL only")
		fs.StringVar(&username, "username", "", "Sign in as this user without a browser (with --password-stdin)")
		fs.BoolVar(&passwordStdin, "password-stdin", false, "Read the password of --username from standard input")
		fs.StringVar(&clientID, "client-id", tenant.AutomationClientID, "Identity provider client of a --username sign-in")
	}
	if err := optionsOnly(fs, args[1:], "tenant "+sub+" takes no arguments; name the tenant with --tenant"); err != nil {
		return err
	}
	if (username != "") != passwordStdin {
		return usageError{"--username and --password-stdin go together: the password is read from standard input, never from an argument"}
	}
	p, _, err := a.prepare(config)
	if err != nil {
		return err
	}
	saved := p.config.Object("tenant")
	if sub == "logout" {
		u, t, err := tenant.Connection(saved, *apiURL, *tenantID)
		if err != nil {
			return err
		}
		return tenant.Logout(u, t, a.out)
	}
	u := strings.TrimRight(*apiURL, "/")
	want := *tenantID
	if saved != nil {
		if u == "" {
			u = strings.TrimRight(saved.String("apiUrl"), "/")
		}
		// Signing in again keeps this project's tenant unless another is asked for.
		if want == "" && strings.EqualFold(u, strings.TrimRight(saved.String("apiUrl"), "/")) {
			want = saved.String("id")
		}
	}
	if u == "" {
		return usageError{"pass --api-url, the tenant API base, e.g. https://api.example.com/api/v1"}
	}
	if !strings.HasPrefix(u, "https://") {
		return errors.New("--api-url must use https")
	}
	var chosen tenant.Membership
	if passwordStdin {
		password, readErr := bufio.NewReader(a.in).ReadString('\n')
		if readErr != nil && readErr != io.EOF {
			return readErr
		}
		chosen, err = tenant.PasswordLogin(u, want, username, strings.TrimRight(password, "\r\n"), clientID, a.out)
	} else {
		var choose tenant.Chooser
		if a.interactive {
			choose = a.chooseTenant
		}
		chosen, err = tenant.Login(u, want, !noBrowser, tenant.CallbackPort, a.out, choose)
	}
	if err != nil {
		return err
	}
	return p.rememberTenant(u, chosen.ID, chosen.Key)
}

// chooseTenant asks which tenant to act on, by number or key.
func (a app) chooseTenant(tenants []tenant.Membership) (tenant.Membership, error) {
	fmt.Fprintln(a.out, "You belong to several tenants:")
	for i, m := range tenants {
		role := ""
		if m.Role != "" {
			role = "  " + m.Role
		}
		fmt.Fprintf(a.out, "  %d. %s%s\n", i+1, m.Label(), role)
	}
	reader := bufio.NewReader(a.in)
	for attempt := 0; attempt < 3; attempt++ {
		fmt.Fprintf(a.out, "Tenant to act on [1-%d]: ", len(tenants))
		line, err := reader.ReadString('\n')
		answer := strings.TrimSpace(line)
		if n, convErr := strconv.Atoi(answer); convErr == nil && n >= 1 && n <= len(tenants) {
			return tenants[n-1], nil
		}
		for _, m := range tenants {
			if answer != "" && (strings.EqualFold(answer, m.Key) || strings.EqualFold(answer, m.ID)) {
				return m, nil
			}
		}
		if err != nil {
			break
		}
	}
	return tenant.Membership{}, errors.New("no tenant chosen; pass --tenant <key>")
}

// rememberTenant records the tenant connection for this configuration (no credential).
func (p *project) rememberTenant(apiURL, tenantID, key string) error {
	connection := ojson.O("apiUrl", apiURL, "id", tenantID)
	if key != "" {
		connection.Set("key", key)
	}
	p.config.Set("tenant", connection)
	return p.save()
}

func (a app) statusOrPush(command string, args []string, config string) error {
	usage := "Usage: mozaik status [--json]\n\nSay whether this checkout is the active version, a stored one, or changed."
	if command == "push" {
		usage = "Usage: mozaik push [--from CONFIGURATION] [--json]\n\n" +
			"Build the package on the tenant's backend and store it as a new version of the active\n" +
			"configuration (or --from). It never activates; review and activate separately.\n" +
			"Re-pushing identical content reports the version already stored."
	}
	fs := newFlags(command, usage, a)
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	from := ""
	if command == "push" {
		fs.StringVar(&from, "from", "", "Source configuration id")
	}
	if err := optionsOnly(fs, args, command+" takes no arguments; choose another configuration with mozaik --config NAME "+command); err != nil {
		return err
	}
	p, _, err := a.prepare(config)
	if err != nil {
		return err
	}
	client, err := a.connect(p, "", "")
	if err != nil {
		return err
	}
	source, err := a.sourceArchive(p)
	if err != nil {
		return err
	}
	var result *ojson.Object
	if command == "status" {
		result, err = tenant.Status(client, source)
	} else {
		result, err = tenant.Push(client, source, from)
	}
	if err != nil {
		return err
	}
	if err := a.printResult(result, *asJSON); err != nil {
		return err
	}
	if result.String("state") == "INVALID" {
		return errors.New("the package is not valid")
	}
	return nil
}

func (a app) printResult(result *ojson.Object, asJSON bool) error {
	if asJSON {
		data, err := ojson.Indented(result)
		if err != nil {
			return err
		}
		a.out.Write(data)
		return nil
	}
	if result.String("state") == "INVALID" {
		fmt.Fprintln(a.out, "The package is not valid:")
		var v struct {
			Issues []tenant.Issue `json:"issues"`
		}
		raw, _ := json.Marshal(result.Values["validation"])
		json.Unmarshal(raw, &v)
		a.printIssues(v.Issues, false)
		return nil
	}
	for _, key := range result.Keys {
		if key == "sinceActive" {
			continue
		}
		value := result.Values[key]
		text, isString := value.(string)
		if !isString {
			raw, _ := json.Marshal(value)
			text = string(raw)
		}
		fmt.Fprintf(a.out, "%s: %s\n", key, text)
	}
	since, ok := result.Values["sinceActive"].(pkg.Difference)
	if !ok {
		return nil
	}
	if len(since.Added)+len(since.Removed)+len(since.Changed) == 0 {
		fmt.Fprintln(a.out, "no file differs from the active version except generated files")
	}
	for _, group := range []struct {
		kind  string
		names []string
	}{{"added", since.Added}, {"removed", since.Removed}, {"changed", since.Changed}} {
		if len(group.names) == 0 {
			continue
		}
		fmt.Fprintf(a.out, "%s since active (%d):\n", group.kind, len(group.names))
		for i, n := range group.names {
			if i == 50 {
				fmt.Fprintf(a.out, "  ... %d more\n", len(group.names)-50)
				break
			}
			line := "  " + n
			if f := since.Fields[n]; len(f) > 0 {
				line += "  fields: " + strings.Join(f, ", ")
			}
			fmt.Fprintln(a.out, line)
		}
	}
	return nil
}

// printIssues prints errors and rare warnings in full; a warning code seen often is
// counted unless verbose.
func (a app) printIssues(issues []tenant.Issue, verbose bool) {
	full := func(i tenant.Issue) {
		fmt.Fprintf(a.out, "%s: %s %s %s\n", i.Severity, i.Code, i.Path, i.Message)
	}
	warnings := map[string][]tenant.Issue{}
	for _, i := range issues {
		if i.Severity == "error" || verbose {
			full(i)
		} else {
			warnings[i.Code] = append(warnings[i.Code], i)
		}
	}
	codes := make([]string, 0, len(warnings))
	for c := range warnings {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	for _, c := range codes {
		found := warnings[c]
		if len(found) <= 3 {
			for _, i := range found {
				full(i)
			}
			continue
		}
		fmt.Fprintf(a.out, "warning: %s x%d (e.g. %s); --verbose lists them\n", c, len(found), found[0].Path)
	}
}

func (a app) kitCommand(args []string, config string) error {
	if len(args) == 0 || args[0] != "install" {
		return usageError{"usage: mozaik kit install [--api-url URL --tenant ID]"}
	}
	fs := newFlags("kit install", "Usage: mozaik kit install [--api-url URL --tenant KEY]\n\n"+
		"Install this CLI's authoring skills under .claude/skills, its reference kit under\n"+
		".mozaik-authoring and a managed block in CLAUDE.md. When the project has a tenant (from\n"+
		"`mozaik tenant login`, or --api-url with --tenant), also add that tenant's admin authoring\n"+
		"MCP server to .mcp.json; Claude Code then signs you in through /mcp. Re-run after\n"+
		"installing a newer CLI.", a)
	apiURL := fs.String("api-url", "", "Tenant API base, e.g. https://api.example.com/api/v1")
	tenantID := fs.String("tenant", "", "Tenant key or id the MCP server acts on; by default the project's tenant")
	clientID := fs.String("client-id", "mozaik-authoring", "OAuth client of the MCP server")
	port := fs.Int("callback-port", 39177, "OAuth callback port of the MCP server")
	// The Studio workspace installs the kit of its validator into a workspace folder.
	profile := fs.String("profile", "claude-code", "")
	from := fs.String("contracts", "", "")
	authoring := fs.String("authoring", "", "")
	workspace := fs.String("workspace", "", "")
	if err := optionsOnly(fs, args[1:], "kit install takes no arguments; run it inside the project folder"); err != nil {
		return err
	}
	if *workspace != "" || *from != "" {
		if *workspace == "" || *from == "" {
			return usageError{"--workspace and --contracts are needed together"}
		}
		files, err := install.FromBundles(*from, *authoring)
		if err != nil {
			return err
		}
		identity, err := install.Install(files, *workspace, *profile, nil)
		if err != nil {
			return err
		}
		fmt.Fprintln(a.out, identity)
		return nil
	}
	p, err := a.loadProject(config)
	if err != nil {
		return err
	}
	// The tenant chosen at `mozaik tenant login` is the default; its key names it too.
	if saved := p.config.Object("tenant"); saved != nil {
		sameAPI := *apiURL == "" || strings.EqualFold(strings.TrimRight(*apiURL, "/"), strings.TrimRight(saved.String("apiUrl"), "/"))
		if sameAPI && (*tenantID == "" || strings.EqualFold(*tenantID, saved.String("key"))) {
			*apiURL, *tenantID = saved.String("apiUrl"), saved.String("id")
		}
	}
	var server *install.MCPServer
	if *apiURL != "" || *tenantID != "" {
		if *apiURL == "" {
			return errors.New("--api-url and --tenant are needed together")
		}
		if *tenantID == "" {
			return errors.New("which tenant? run `mozaik tenant login --api-url " + *apiURL + "` first, or pass --tenant <id>")
		}
		if !uuidLike.MatchString(*tenantID) && !tenantKeyLike.MatchString(*tenantID) {
			return errors.New("--tenant must be the tenant key (as in the tenant's address) or its id")
		}
		if !strings.HasPrefix(*apiURL, "https://") {
			return errors.New("--api-url must use https")
		}
		server = &install.MCPServer{URL: strings.TrimRight(*apiURL, "/") + "/admin/authoring/mcp",
			Tenant: strings.ToLower(*tenantID), ClientID: *clientID, CallbackPort: *port}
	}
	k, err := a.kit()
	if err != nil {
		return err
	}
	files, err := k.InstallFiles()
	if err != nil {
		return err
	}
	identity, err := install.Install(files, p.root, "claude-code", server)
	if err != nil {
		return err
	}
	if server != nil {
		key := ""
		if saved := p.config.Object("tenant"); saved != nil && strings.EqualFold(saved.String("id"), server.Tenant) {
			key = saved.String("key")
		}
		if err := p.rememberTenant(strings.TrimRight(*apiURL, "/"), server.Tenant, key); err != nil {
			return err
		}
	}
	fmt.Fprintln(a.out, "Installed authoring kit "+identity[:12]+" in .claude/skills and CLAUDE.md")
	if server != nil {
		fmt.Fprintln(a.out, "Added the mozaik MCP server to .mcp.json; sign in with /mcp in Claude Code")
	}
	return nil
}

func (a app) reviewOrActivate(command string, args []string, config string) error {
	usage := "Usage: mozaik review [VERSION] [--json]\n\n" +
		"Show what activating a stored version would do: its validation, blockers, warnings and\n" +
		"the changes to the tenant. VERSION is a configuration id; without it, the version holding\n" +
		"this checkout's package (as `mozaik push` stored it)."
	if command == "activate" {
		usage = "Usage: mozaik activate [VERSION] [--yes] [--json]\n\n" +
			"Activate a stored version on the tenant. It reviews the version first, asks you to\n" +
			"confirm, and activates exactly what was reviewed: if the version or the active\n" +
			"configuration changed meanwhile, the tenant refuses. The tenant prepares the release,\n" +
			"prepares its runtime and publishes it; run the command again to resume after an\n" +
			"interruption. VERSION is a configuration id;\n" +
			"without it, the version holding this checkout's package. Activation changes the\n" +
			"live tenant and is not guaranteed to be undone by activating the previous version."
	}
	fs := newFlags(command, usage, a)
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	yes := false
	if command == "activate" {
		fs.BoolVar(&yes, "yes", false, "Activate without asking (for scripts)")
	}
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 1 {
		return usageError{command + " takes at most one VERSION"}
	}
	p, _, err := a.prepare(config)
	if err != nil {
		return err
	}
	u, t, err := tenant.Connection(p.config.Object("tenant"), "", "")
	if err != nil {
		return err
	}
	client := a.tenant(u, t)
	id := ""
	if len(positional) == 1 {
		id = positional[0]
	} else {
		source, err := a.sourceArchive(p)
		if err != nil {
			return err
		}
		if id, err = tenant.Resolve(client, source, ""); err != nil {
			if command != "activate" || !tenant.InMaintenance(err) {
				return err
			}
			// The tenant builds no package during maintenance: resume the stopped version.
			if id, err = tenant.Stopped(client); err != nil {
				return err
			}
		}
	}
	if command == "review" {
		review, err := client.Review(id)
		if err != nil {
			return err
		}
		if *asJSON {
			raw, err := ojson.Parse(review.Raw)
			if err != nil {
				return err
			}
			data, err := ojson.Indented(raw)
			if err != nil {
				return err
			}
			a.out.Write(data)
		} else {
			a.printReview(review, t)
		}
		if len(tenant.Blocked(review)) > 0 && review.Snapshot.ActiveConfigurationID != review.Snapshot.Configuration.ID {
			return errors.New("this version cannot be activated as it is")
		}
		return nil
	}
	result, err := tenant.Activate(client, id, func(review tenant.Review) error {
		if !*asJSON {
			a.printReview(review, t)
		}
		if yes {
			return nil
		}
		if !a.interactive {
			return errors.New("activation needs a confirmation; run it in a terminal, or pass --yes")
		}
		want := label(review.Snapshot.Configuration)
		fmt.Fprintf(a.out, "Activate %s on tenant %s? Type %q to confirm: ", want, t, want)
		answer, _ := bufio.NewReader(a.in).ReadString('\n')
		if strings.TrimSpace(answer) != want {
			return errors.New("not activated")
		}
		return nil
	}, func(state string) { fmt.Fprintln(a.err, state) })
	if err != nil {
		return err
	}
	return a.printResult(result, *asJSON)
}

func (a app) seedCommand(args []string, config string) error {
	usage := "Usage: mozaik seed [VERSION] [--dry-run] [--yes] [--json]\n\n" +
		"Create the organization a stored version seeds (its units, people and relations) where\n" +
		"the tenant lacks it. Seeds never change or remove what the tenant has: the tenant owns its\n" +
		"organization. A person whose email matches a member becomes that member; anyone else is a\n" +
		"new member without administrator rights. VERSION is a configuration id; without it, the\n" +
		"version holding this checkout's package (as `mozaik push` stored it).\n\n" +
		"Then load the datasets the configuration's \"seed\" in mozaik.json names, through the\n" +
		"tenant's dataset imports: mode replace loads a table again when its file changed, mode once\n" +
		"only fills an empty table. A table that still holds its file is unchanged and nothing is\n" +
		"sent.\n\n" +
		"Then import the document sets its \"seed\" names (\"documents\"), through the tenant's\n" +
		"document imports: mode replace imports a set again when it changed (its documents are\n" +
		"updated in place), mode once only imports a set never imported. A set whose content is\n" +
		"imported is unchanged. It shows what it would do and asks you to confirm."
	fs := newFlags("seed", usage, a)
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	dryRun := fs.Bool("dry-run", false, "Only show what would be created")
	yes := fs.Bool("yes", false, "Apply without asking (for scripts)")
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 1 {
		return usageError{"seed takes at most one VERSION"}
	}
	p, k, err := a.prepare(config)
	if err != nil {
		return err
	}
	datasets, tables, documentSets, documents, err := a.seededDatasets(p, k)
	if err != nil {
		return err
	}
	u, t, err := tenant.Connection(p.config.Object("tenant"), "", "")
	if err != nil {
		return err
	}
	client := a.tenant(u, t)
	var data tenant.Datasets
	if len(datasets) > 0 {
		var ok bool
		if data, ok = client.(tenant.Datasets); !ok {
			return errors.New("this tenant client cannot reach datasets")
		}
	}
	var imports tenant.DocumentImports
	if len(documentSets) > 0 {
		var ok bool
		if imports, ok = client.(tenant.DocumentImports); !ok {
			return errors.New("this tenant client cannot reach document imports")
		}
	}
	id := ""
	if len(positional) == 1 {
		id = positional[0]
	} else {
		source, err := a.sourceArchive(p)
		if err != nil {
			return err
		}
		if id, err = tenant.Resolve(client, source, ""); err != nil {
			return err
		}
	}
	preview, err := client.Seed(id, true)
	if err != nil {
		return err
	}
	var plans []seedDatasetPlan
	for _, d := range datasets {
		plan, err := planSeed(data, d, tables[d.name])
		if err != nil {
			return err
		}
		plans = append(plans, plan)
	}
	var documentPlans []*documentPlan
	for _, d := range documentSets {
		prefix := seedImportPrefix(d.name)
		plan, err := planDocuments(imports, d, documents[d.name], prefix, prefix+documents[d.name].digest[:40], "seed")
		if err != nil {
			return err
		}
		documentPlans = append(documentPlans, plan)
	}
	if *dryRun || (len(preview.Created) == 0 && changes(plans) == 0 && documentChanges(documentPlans) == 0) {
		return a.printSeed(preview, plans, documentPlans, false, *asJSON)
	}
	if !*asJSON {
		a.printSeed(preview, plans, documentPlans, false, false)
	}
	if !*yes {
		if !a.interactive {
			return errors.New("seeding needs a confirmation; run it in a terminal, or pass --yes")
		}
		fmt.Fprintf(a.out, "Apply these on tenant %s? [y/N] ", t)
		answer, _ := bufio.NewReader(a.in).ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
			return errors.New("nothing seeded")
		}
	}
	result := preview
	if len(preview.Created) > 0 {
		if result, err = client.Seed(id, false); err != nil {
			return err
		}
	}
	for _, d := range plans {
		for _, table := range d.Tables {
			if table.Action != "load" && table.Action != "replace" {
				continue
			}
			if err := a.applySeed(data, d.Dataset, table, *asJSON); err != nil {
				a.printSeed(result, plans, documentPlans, true, *asJSON)
				return err
			}
		}
	}
	for _, plan := range documentPlans {
		if plan.Action == "unchanged" || plan.Action == "skip" {
			continue
		}
		if err := a.applyDocuments(imports, plan, *asJSON); err != nil {
			a.printSeed(result, plans, documentPlans, true, *asJSON)
			return err
		}
	}
	return a.printSeed(result, plans, documentPlans, true, *asJSON)
}

// seededDatasets reads and checks the datasets the configuration seeds, before anything is sent.
// It also reads and checks the document sets the configuration seeds.
func (a app) seededDatasets(p *project, k *kit.Kit) ([]seedDataset, map[string][]seedTable, []documentSet, map[string]loadedSet, error) {
	if _, present := p.config.Get("seed"); !present {
		return nil, nil, nil, nil, nil
	}
	contracts, err := check.Load(k.Contracts)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	assembled, err := a.assemble(p)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	defer assembled.Close()
	report, err := contracts.Inspect(assembled.Dir)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	datasets, tables, issues := p.seedCheck(report.Datasets)
	sets, documents, documentIssues := p.seedDocumentCheck(&report)
	issues = append(issues, documentIssues...)
	if len(issues) > 0 {
		for _, issue := range issues {
			fmt.Fprintln(a.out, "error: "+issue.File+" "+issue.Path+" "+issue.Message)
		}
		return nil, nil, nil, nil, fmt.Errorf("the seed in mozaik.json has %d error(s); nothing was seeded", len(issues))
	}
	return datasets, tables, sets, documents, nil
}

// printSeed reports the organization seed and, after it, each seeded dataset's tables: as JSON,
// the tenant's organization result with "datasets" added.
func (a app) printSeed(r tenant.SeedResult, plans []seedDatasetPlan, documents []*documentPlan, applied, asJSON bool) error {
	if asJSON {
		raw, err := ojson.ParseObject(r.Raw)
		if err != nil {
			return err
		}
		if plans == nil {
			plans = []seedDatasetPlan{}
		}
		raw.Set("datasets", plans)
		if documents == nil {
			documents = []*documentPlan{}
		}
		raw.Set("documents", documents)
		data, err := ojson.Indented(raw)
		if err != nil {
			return err
		}
		a.out.Write(data)
		return nil
	}
	defer a.printDocumentPlans(documents, applied)
	defer a.printSeedDatasets(plans, applied)
	verb := "created"
	if r.DryRun {
		verb = "would create"
	}
	if len(r.Created) == 0 {
		fmt.Fprintf(a.out, "Nothing to create: the tenant already has all %d seeded item(s)\n", len(r.Kept))
	} else {
		fmt.Fprintf(a.out, "%s %d item(s), kept %d the tenant already has\n", verb, len(r.Created), len(r.Kept))
		for _, e := range r.Created {
			fmt.Fprintf(a.out, "  + %s %s\n", e.Kind, seedKey(e.Kind, e.Key))
		}
	}
	for _, p := range r.Problems {
		fmt.Fprintf(a.out, "  ! %s %s: %s (%s)\n", p.Kind, seedKey(p.Kind, p.Key), p.Message, p.Code)
	}
	if len(r.Problems) > 0 && !r.DryRun {
		return fmt.Errorf("%d seed(s) were not applied", len(r.Problems))
	}
	return nil
}

// seedKey prints a relation the way it reads: the tenant names it "parent TYPE child", but
// "team MEMBER_OF department" is what the seed means.
func seedKey(kind, key string) string {
	parts := strings.Fields(key)
	if kind != "relation" || len(parts) != 3 {
		return key
	}
	return parts[2] + " " + parts[1] + " " + parts[0]
}

// changedKeys names what a change line counts, a few of each kind; --json lists them all.
func changedKeys(added, removed, changed []string) string {
	var parts []string
	for _, kind := range []struct {
		sign string
		keys []string
	}{{"+", added}, {"-", removed}, {"~", changed}} {
		if len(kind.keys) == 0 {
			continue
		}
		shown := kind.keys[:min(len(kind.keys), 5)]
		part := kind.sign + strings.Join(shown, ", "+kind.sign)
		if more := len(kind.keys) - len(shown); more > 0 {
			part += fmt.Sprintf(" and %d more", more)
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, "; ") + ")"
}

// label is how a person names a version: its version label, else its id.
func label(c tenant.Configuration) string {
	if s, ok := c.VersionLabel.(string); ok && s != "" {
		return s
	}
	return c.ID
}

func (a app) printReview(r tenant.Review, tenantID string) {
	s := r.Snapshot
	fmt.Fprintf(a.out, "version: %s (%s) on tenant %s\n", label(s.Configuration), s.Configuration.ID, tenantID)
	switch {
	case s.ActiveConfigurationID == s.Configuration.ID:
		fmt.Fprintln(a.out, "active: this version is the active one")
	case s.ActiveConfigurationID == "":
		fmt.Fprintln(a.out, "active: none")
	default:
		fmt.Fprintln(a.out, "active: "+s.ActiveConfigurationID)
	}
	a.printIssues(r.Validation.Issues, false)
	for _, i := range r.Plan.BlockingIssues {
		fmt.Fprintf(a.out, "blocker: %s %s %s\n", i.Code, i.Path, i.Message)
	}
	if n := len(r.Plan.Warnings); n > 0 {
		shown := min(n, 5)
		for _, w := range r.Plan.Warnings[:shown] {
			fmt.Fprintf(a.out, "plan warning: %s %s\n", w.Code, w.Message)
		}
		if n > shown {
			fmt.Fprintf(a.out, "plan warning: %d more; --json lists them\n", n-shown)
		}
	}
	for _, c := range r.Plan.ChangeSummary {
		if c.AddedCount+c.RemovedCount+c.ChangedCount > 0 {
			fmt.Fprintf(a.out, "changes: %s +%d -%d ~%d%s\n", c.Category, c.AddedCount, c.RemovedCount, c.ChangedCount,
				changedKeys(c.AddedKeys, c.RemovedKeys, c.ChangedKeys))
		}
	}
	// What stays as it is is counted, not listed.
	unchanged, shown := 0, 0
	for _, action := range r.Plan.Actions {
		if strings.HasSuffix(action.Type, "_UNCHANGED") {
			unchanged++
			continue
		}
		if shown++; shown > 15 {
			continue
		}
		fmt.Fprintf(a.out, "action: %s %s %s\n", action.Type, action.Target, action.Summary)
	}
	if shown > 15 {
		fmt.Fprintf(a.out, "action: %d more; --json lists them\n", shown-15)
	}
	if unchanged > 0 {
		fmt.Fprintf(a.out, "unchanged: %d items stay as they are\n", unchanged)
	}
	if blocked := tenant.Blocked(r); len(blocked) > 0 {
		fmt.Fprintln(a.out, "activation: blocked")
	} else {
		fmt.Fprintln(a.out, "activation: allowed")
	}
}
