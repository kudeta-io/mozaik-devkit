package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

const documentsUsage = `Usage: mozaik documents <command>

Commands:
  import FOLDER   Create or update documents from a folder, through the tenant's document imports

Run mozaik documents <command> --help for its flags.
`

var sourceSystemPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,49}$`)

func (a app) documentsCommand(args []string, config string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(a.out, documentsUsage)
		if len(args) == 0 {
			return usageError{"a documents command is required"}
		}
		return nil
	}
	if args[0] == "import" {
		return a.documentsImport(args[1:], config)
	}
	return usageError{"unknown documents command " + args[0] + "\n\n" + documentsUsage}
}

func (a app) documentsImport(args []string, config string) error {
	usage := "Usage: mozaik documents import FOLDER [--system NAME] [--key KEY] [--stages MODE] [--plan] [--yes] [--json]\n\n" +
		"Create documents in the tenant from FOLDER, as `mozaik seed` does for a seeded document set:\n" +
		"FOLDER holds documents.jsonl (one document per line, with its type, metadata, text,\n" +
		"relations, access and source history) and the files it names, and optionally\n" +
		"dossiers.json. Each document is found again by its externalId within --system: a second\n" +
		"run updates the documents that changed and leaves the others. Content the tenant already\n" +
		"holds is not sent again, so an interrupted import resumes where it stopped.\n\n" +
		"The import is named KEY (default: the folder's name) and its content: the same folder\n" +
		"imported again is unchanged and nothing is sent."
	fs := newFlags("documents import", usage, a)
	system := fs.String("system", "import", "The source system the documents come from; their externalIds are unique within it")
	key := fs.String("key", "", "Names the import (default: the folder's name)")
	stages := fs.String("stages", "fill-gaps", "Ingestion of documents that set no stages: none, fill-gaps or full")
	planOnly := fs.Bool("plan", false, "Only show what would be imported")
	yes := fs.Bool("yes", false, "Import without asking (for scripts)")
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return usageError{"documents import takes one FOLDER\n\n" + usage}
	}
	if !sourceSystemPattern.MatchString(*system) {
		return usageError{"--system takes lower-case letters, digits, '.', '_' and '-' (at most 50)"}
	}
	if !stageModes[*stages] {
		return usageError{"--stages takes none, fill-gaps or full"}
	}
	dir, err := filepath.Abs(positional[0])
	if err != nil {
		return err
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return fmt.Errorf("%s: no such folder", positional[0])
	}
	name := *key
	if name == "" {
		name = filepath.Base(dir)
	}
	set := documentSet{name: name, from: positional[0], mode: seedReplace, stages: *stages, field: positional[0], dir: dir}
	loaded, issues := set.load("", nil)
	if len(issues) > 0 {
		for _, issue := range issues {
			fmt.Fprintln(a.out, "error: "+issue.Message)
		}
		return fmt.Errorf("%s has %d error(s); nothing was imported", positional[0], len(issues))
	}
	p, err := a.loadProject(config)
	if err != nil {
		return err
	}
	u, t, err := tenant.Connection(p.config.Object("tenant"), "", "")
	if err != nil {
		return err
	}
	client, ok := a.tenant(u, t).(tenant.DocumentImports)
	if !ok {
		return errors.New("this tenant client cannot reach document imports")
	}
	sum := sha256.Sum256([]byte(*system + "\x00" + name))
	prefix := "import-" + hex.EncodeToString(sum[:])[:12] + "-"
	plan, err := planDocuments(client, set, loaded, prefix, prefix+loaded.digest[:40], *system)
	if err != nil {
		return err
	}
	plan.label = "Import " + name
	plans := []*documentPlan{plan}
	if *planOnly || documentChanges(plans) == 0 {
		return a.printDocuments(plans, false, *asJSON)
	}
	if !*asJSON {
		a.printDocumentPlans(plans, false)
	}
	if !*yes {
		if !a.interactive {
			return errors.New("importing needs a confirmation; run it in a terminal, or pass --yes")
		}
		if !a.confirm(fmt.Sprintf("Import into tenant %s? [y/N] ", t)) {
			return errors.New("nothing imported")
		}
	}
	if err := a.applyDocuments(client, plan, *asJSON); err != nil {
		a.printDocuments(plans, true, *asJSON)
		return err
	}
	return a.printDocuments(plans, true, *asJSON)
}

func (a app) printDocuments(plans []*documentPlan, applied, asJSON bool) error {
	if asJSON {
		data, _ := json.MarshalIndent(plans[0], "", "  ")
		fmt.Fprintln(a.out, string(data))
		return nil
	}
	a.printDocumentPlans(plans, applied)
	return nil
}
