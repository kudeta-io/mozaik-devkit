package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/testkit"
)

func contracts(t *testing.T) *Contracts {
	t.Helper()
	c, err := Load(testkit.Kit(t).Contracts)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func example(t *testing.T, name string) string {
	dir := filepath.Join(t.TempDir(), "p")
	testkit.Copy(t, filepath.Join(testkit.Devkit(), "examples", name), dir)
	return dir
}

func edit(t *testing.T, file string, change func(map[string]any)) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatal(err)
	}
	change(value)
	data, _ = json.Marshal(value)
	os.WriteFile(file, data, 0o644)
}

func withCatalogs(t *testing.T) *Contracts {
	t.Helper()
	catalogs, err := LoadCatalogs(testkit.Kit(t).Docs)
	if err != nil || catalogs == nil {
		t.Fatal("the kit's catalogs load", err)
	}
	return contracts(t).WithCatalogs(catalogs)
}

func TestEveryExamplePackagePasses(t *testing.T) {
	c := withCatalogs(t) // without a warning either: examples use only cataloged actions and tools
	manifests, _ := filepath.Glob(filepath.Join(testkit.Devkit(), "examples/*/package-manifest.json"))
	if len(manifests) == 0 {
		t.Fatal("no examples")
	}
	for _, m := range manifests {
		issues, err := c.Package(filepath.Dir(m))
		if err != nil || len(issues) > 0 {
			t.Errorf("%s: %v %v", filepath.Base(filepath.Dir(m)), err, issues)
		}
	}
}

func TestSchemaErrorsNameTheFileAndTheLocation(t *testing.T) {
	dir := example(t, "scheduled-maintenance-package")
	edit(t, filepath.Join(dir, "modules/base/src/schedules/check-service-levels.json"), func(v map[string]any) {
		v["trigger"] = map[string]any{"type": "WEEKLY"}
	})
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].File != "modules/base/src/schedules/check-service-levels.json" ||
		issues[0].Path != "/trigger/type" || issues[0].Keyword != "enum" || !strings.Contains(issues[0].Message, "'DAILY'") {
		t.Fatalf("%+v", issues)
	}
}

func TestBrokenJSONMissingFilesAndEscapingPathsAreReported(t *testing.T) {
	dir := example(t, "scheduled-maintenance-package")
	edit(t, filepath.Join(dir, "package-manifest.json"), func(v map[string]any) {
		v["modules"] = append(v["modules"].([]any),
			map[string]any{"namespace": "gone", "key": "gone", "path": "modules/gone"},
			map[string]any{"namespace": "out", "key": "out", "path": "../outside"})
	})
	os.WriteFile(filepath.Join(dir, "modules/base/manifest.json"), []byte("{"), 0o644)
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	var messages []string
	for _, i := range issues {
		messages = append(messages, i.File+": "+i.Message)
	}
	text := strings.Join(messages, "\n")
	for _, want := range []string{"modules/base/manifest.json: Invalid JSON", "modules/gone/manifest.json: File is missing", "'../outside'",
		"Path leaves the package: ../outside"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
}

func TestEveryFailingKeywordIsReportedAsTheReferenceCheckDid(t *testing.T) {
	// The validator stops at a wrong type or enum; the other keywords still count.
	dir := example(t, "gmail-intake-package")
	edit(t, filepath.Join(dir, "modules/base/src/sources/connections/secondary.json"), func(v map[string]any) {
		v["mailboxAddress"] = "2020-13-40"
	})
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	keywords := map[string]bool{}
	for _, i := range issues {
		keywords[i.Path+" "+i.Keyword] = true
	}
	if !keywords["/mailboxAddress format"] || !keywords["/mailboxAddress pattern"] {
		t.Fatalf("%+v", issues)
	}
}

func TestDraftingGraphsComposeIntoTheirModuleSchema(t *testing.T) {
	c := contracts(t)
	graphs := filepath.Join(testkit.Devkit(), "examples/structured-drafting-package/modules/drafting/src/agentGraphs")
	for _, name := range []string{"create", "rewrite"} {
		data, err := os.ReadFile(filepath.Join(graphs, name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var value any
		json.Unmarshal(data, &value)
		for schema, doc := range map[string]any{
			"definitions/agentGraphs-agentGraphs.schema.json": value,
			"modules/agent-graphs.schema.json":                map[string]any{"agentGraphs": []any{value}},
		} {
			// Numbers as the check reads them.
			raw, _ := json.Marshal(doc)
			parsed, _ := decode(raw)
			issues, err := c.Validate(schema, parsed)
			if err != nil || len(issues) > 0 {
				t.Errorf("%s in %s: %v %v", name, schema, err, issues)
			}
		}
	}
}

func TestFilesOutsideTheModulesAreRefusedAsTheTenantDoes(t *testing.T) {
	dir := example(t, "scheduled-maintenance-package")
	os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("notes"), 0o644)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	os.WriteFile(filepath.Join(dir, ".git", "config"), []byte(""), 0o644)
	// An unselected module folder is never sent, so the tenant never sees it.
	os.MkdirAll(filepath.Join(dir, "modules", "unselected"), 0o755)
	os.WriteFile(filepath.Join(dir, "modules", "unselected", "manifest.json"), []byte("{}"), 0o644)
	if issues, err := contracts(t).Package(dir); err != nil || len(issues) > 0 {
		t.Fatalf("authoring notes and hidden files are accepted: %v %v", err, issues)
	}
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("notes"), 0o644)
	issues, err := contracts(t).Package(dir)
	if err != nil || len(issues) != 1 || issues[0].File != "README.md" || issues[0].Keyword != "composition" {
		t.Fatalf("a stray file is reported: %v %v", err, issues)
	}
}

func TestUnknownActionsAndToolRulesAreWarnings(t *testing.T) {
	dir := example(t, "scheduled-maintenance-package")
	schedules, _ := filepath.Glob(filepath.Join(dir, "modules/*/src/schedules/*.json"))
	if len(schedules) == 0 {
		t.Fatal("no schedule in the example")
	}
	edit(t, schedules[0], func(s map[string]any) {
		s["action"].(map[string]any)["actionKey"] = "platform.case.inventedAction"
	})
	issues, err := withCatalogs(t).Package(dir)
	if err != nil || len(issues) != 1 || issues[0].Severity != Warning || issues[0].Path != "/action/actionKey" ||
		!strings.Contains(issues[0].Message, "platform.case.inventedAction") {
		t.Fatalf("an unknown action key is a warning: %v %v", err, issues)
	}
	if Errors(issues) != 0 {
		t.Fatal("a warning does not fail the check")
	}
	if issues, _ := contracts(t).Package(dir); len(issues) != 0 {
		t.Fatalf("without catalogs there is nothing to compare with: %v", issues)
	}
}

func TestToolRulesMatchAsTheRuntimeDoes(t *testing.T) {
	tools := []string{"documents.read", "documents.files.read", "knowledge.context.retrieve"}
	for rule, want := range map[string]bool{
		"documents.read": true, "documents.*": true, "documents.**": true, "documents.files.*": true,
		"documents.*.read": true, "*.read": true, "documents.write": false, "invoices.**": false,
		"knowledge.*": false, "knowledge.*.retrieve": true,
	} {
		got := false
		for _, tool := range tools {
			got = got || toolMatches(rule, tool)
		}
		if got != want {
			t.Errorf("%s: matched %v, want %v", rule, got, want)
		}
	}
}

func TestAMissingSettingsDocumentIsCheckedAsTheTenantDoes(t *testing.T) {
	// #230: the tenant reads a missing settings.json as {} and validates it, so a secrets folder
	// without one is refused for its required apiVersion and kind.
	dir := example(t, "review-package")
	edit(t, filepath.Join(dir, "modules/base/manifest.json"), func(v map[string]any) {
		v["definitions"].(map[string]any)["secrets"] = "src/secrets"
	})
	secrets := filepath.Join(dir, "modules/base/src/secrets")
	os.MkdirAll(secrets, 0o755)
	os.WriteFile(filepath.Join(secrets, "openai-api-key.json"), []byte(`{"key":"openai-api-key"}`), 0o644)
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, i := range issues {
		found = append(found, i.File+" "+i.Path+" "+i.Message)
	}
	text := strings.Join(found, "\n")
	if len(issues) != 2 || !strings.Contains(text, "modules/base/src/secrets ") ||
		!strings.Contains(text, "apiVersion") || !strings.Contains(text, "kind") {
		t.Fatalf("want the missing apiVersion and kind at the folder, got\n%s", text)
	}
	os.WriteFile(filepath.Join(secrets, "settings.json"),
		[]byte(`{"apiVersion":"mozaik.kudeta.io/secrets/v1","kind":"SecretsModule"}`), 0o644)
	if issues, err := contracts(t).Package(dir); err != nil || len(issues) > 0 {
		t.Fatalf("%v %+v", err, issues)
	}
}
