package check

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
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

func TestAnEmptyDefinitionFolderIsReportedAsTheTenantDoes(t *testing.T) {
	dir := example(t, "invoice-routing-package")
	module := filepath.Join(dir, "modules/invoices")
	edit(t, filepath.Join(module, "manifest.json"), func(v map[string]any) {
		v["definitions"].(map[string]any)["views"] = "src/views"
	})
	// Only a hidden file: the package does not carry it, so the tenant sees no folder.
	os.MkdirAll(filepath.Join(module, "src/views"), 0o755)
	os.WriteFile(filepath.Join(module, "src/views/.keep"), nil, 0o644)
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].File != "modules/invoices/src/views" || !strings.Contains(issues[0].Message, "empty folder: views") {
		t.Fatalf("%+v", issues)
	}
}

func TestAuthorizationInANamespacedModuleIsRefusedAsTheTenantDoes(t *testing.T) {
	dir := example(t, "invoice-routing-package")
	module := filepath.Join(dir, "modules/invoices")
	edit(t, filepath.Join(module, "manifest.json"), func(v map[string]any) {
		v["definitions"].(map[string]any)["authorization"] = "src/authorization.json"
	})
	os.WriteFile(filepath.Join(module, "src/authorization.json"), []byte("{}"), 0o644)
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range issues {
		if i.File == "modules/invoices/manifest.json" && i.Path == "/definitions/authorization" && strings.Contains(i.Message, "definitionNamespace") {
			return
		}
	}
	t.Fatalf("%+v", issues)
}

func TestTranslationKeysOutsideCatalogAndSystemAreRefused(t *testing.T) {
	keys := propertyKeys("# comment \\\n! other\ncatalog.a.label=A\nbase.nav.work = Work \\\n  continued=not a key\nsystem.x:Y\n\nesc\\=aped=1\n")
	if want := []string{"catalog.a.label", "base.nav.work", "system.x", "esc=aped"}; !reflect.DeepEqual(keys, want) {
		t.Fatal(keys)
	}
	dir := example(t, "invoice-routing-package")
	module := filepath.Join(dir, "modules/invoices")
	edit(t, filepath.Join(module, "manifest.json"), func(v map[string]any) {
		v["definitions"].(map[string]any)["translations"] = "src/translations"
	})
	os.MkdirAll(filepath.Join(module, "src/translations"), 0o755)
	os.WriteFile(filepath.Join(module, "src/translations/messages.properties"), []byte("catalog.ok=Ok\nbase.nav.work=Work\n"), 0o644)
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Path != "/base.nav.work" || !strings.Contains(issues[0].Message, "must start with catalog.") {
		t.Fatalf("%+v", issues)
	}
}

func TestARepeatedModelIdIsReportedBeforeTheEngineRefusesIt(t *testing.T) {
	problems := modelProblems([]byte(`<definitions><process id="p"><subProcess id="review">` +
		`<sequenceFlow id="reviewed"/></subProcess><sequenceFlow id="reviewed"/></process></definitions>`))
	if len(problems) != 1 || !strings.Contains(problems[0], "reviewed") {
		t.Fatal(problems)
	}
	if problems := modelProblems([]byte(`<a id="x"><b id="y"/></a>`)); len(problems) != 0 {
		t.Fatal(problems)
	}
	if problems := modelProblems([]byte(`<a id="x"><b></a>`)); len(problems) != 1 {
		t.Fatal(problems)
	}
}

func TestAnActionOnALoopInTheSameScopeIsReported(t *testing.T) {
	model := func(iteration string) []byte {
		return []byte(`<definitions xmlns:mozaik="urn:m"><process id="p">` +
			`<serviceTask id="search"><extensionElements><mozaik:action key="platform.search"` + iteration + `/></extensionElements></serviceTask>` +
			`<exclusiveGateway id="found"/><userTask id="obtain"/>` +
			`<sequenceFlow id="a" sourceRef="search" targetRef="found"/>` +
			`<sequenceFlow id="b" sourceRef="found" targetRef="obtain"/>` +
			`<sequenceFlow id="c" sourceRef="obtain" targetRef="search"/>` +
			`<subProcess id="round"><serviceTask id="inner"><extensionElements><mozaik:action key="x"/></extensionElements></serviceTask></subProcess>` +
			`<sequenceFlow id="d" sourceRef="found" targetRef="round"/><sequenceFlow id="e" sourceRef="round" targetRef="found"/>` +
			`</process></definitions>`)
	}
	if problems := loopedActions(model("")); len(problems) != 1 || !strings.Contains(problems[0], "search") {
		t.Fatal("only the action looped in its own scope is reported", problems)
	}
	if problems := loopedActions(model(` iterationVariable="round"`)); len(problems) != 0 {
		t.Fatal("a counted action is not", problems)
	}
}

func TestASecretWithoutNameAndTypeIsReportedBeforeActivationDropsIt(t *testing.T) {
	dir := example(t, "invoice-routing-package")
	module := filepath.Join(dir, "modules/invoices")
	edit(t, filepath.Join(module, "manifest.json"), func(v map[string]any) {
		v["definitions"].(map[string]any)["secrets"] = "src/secrets"
	})
	os.MkdirAll(filepath.Join(module, "src/secrets"), 0o755)
	os.WriteFile(filepath.Join(module, "src/secrets/settings.json"), []byte(`{"apiVersion":"mozaik.kudeta.io/secrets/v1","kind":"SecretsModule"}`), 0o644)
	os.WriteFile(filepath.Join(module, "src/secrets/erp.json"), []byte(`{"key":"invoices.erp-key"}`), 0o644)
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, i := range issues {
		if strings.HasSuffix(i.File, "src/secrets/erp.json") {
			found[i.Path+" "+i.Keyword] = true
		}
	}
	if !found["/name secrets.name.missing"] || !found["/type secrets.type.missing"] {
		t.Fatalf("%+v", issues)
	}
}

func TestAnUnknownIconKeyIsAWarning(t *testing.T) {
	dir := example(t, "dashboard-package")
	edit(t, filepath.Join(dir, "modules/base/src/spaces/operations.json"), func(v map[string]any) {
		v["icon"] = "check-circle"
	})
	issues, err := withCatalogs(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, i := range issues {
		if strings.Contains(i.Message, "icon") {
			found++
			if i.Severity != Warning || !strings.Contains(i.Message, "check-circle") || !strings.Contains(i.Message, "did you mean circle-check") {
				t.Fatal(i)
			}
		}
	}
	if found != 1 {
		t.Fatal("one warning for the unknown icon", issues)
	}
}

func TestEntitySeedValuesAreCheckedAgainstTheirType(t *testing.T) {
	dir := example(t, "dashboard-package")
	module := filepath.Join(dir, "modules/base")
	edit(t, filepath.Join(module, "manifest.json"), func(v map[string]any) {
		d := v["definitions"].(map[string]any)
		d["entityTypes"] = "src/entity-types"
		d["entitySeeds"] = "src/entity-seeds"
	})
	write := func(name, text string) {
		path := filepath.Join(module, "src", name)
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(text), 0o644)
	}
	write("entity-types/unit.json", `{"key": "base.unit", "label": "Unit", "identityAttributes": ["code"], "attributes": [
		{"key": "code", "label": "Code", "valueType": "IDENTIFIER", "required": true, "identifierRole": "STRONG"},
		{"key": "kind", "label": "Kind", "valueType": "SELECT", "enumValues": ["FLAT", "PARKING"]},
		{"key": "area", "label": "Area", "valueType": "DECIMAL", "decimalScale": 1},
		{"key": "since", "label": "Since", "valueType": "DATE"}]}`)
	write("entity-seeds/entities/good.json", `{"seedId": "base.good", "entityTypeKey": "base.unit", "displayName": "Good",
		"attributes": {"code": "U1", "kind": "FLAT", "area": "82.5", "since": "2026-01-31"}}`)
	write("entity-seeds/entities/bad.json", `{"seedId": "base.bad", "entityTypeKey": "base.unit", "displayName": "Bad",
		"attributes": {"kind": "HOUSE", "area": 82.0, "since": "31.01.2026", "rooms": "3"}}`)
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, i := range issues {
		if i.Keyword == "entitySeed" {
			if !strings.HasSuffix(i.File, "bad.json") || i.Severity == Warning {
				t.Fatal(i)
			}
			got = append(got, i.Path)
		}
	}
	sort.Strings(got)
	want := []string{"/attributes", "/attributes/area", "/attributes/kind", "/attributes/rooms", "/attributes/since"}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got, issues)
	}
}

func TestEntitySeedsUseTheAttributesOfParentTypes(t *testing.T) {
	r := &run{namespace: "base"}
	r.collectEntityType(map[string]any{"key": "party", "abstract": true, "attributes": []any{
		map[string]any{"key": "name", "valueType": "TEXT", "required": true}}})
	r.collectEntityType(map[string]any{"key": "company", "parentEntityTypeKey": "party", "attributes": []any{
		map[string]any{"key": "vat", "valueType": "IDENTIFIER"}}})
	r.collectEntityType(map[string]any{"key": "other", "parentEntityTypeKey": "elsewhere.type", "attributes": []any{}})
	r.collectEntitySeed("good.json", map[string]any{"entityTypeKey": "base.company", "attributes": map[string]any{"name": "A", "vat": "1"}})
	r.collectEntitySeed("unnamed.json", map[string]any{"entityTypeKey": "company", "attributes": map[string]any{"vat": "1"}})
	r.collectEntitySeed("abstract.json", map[string]any{"entityTypeKey": "party", "attributes": map[string]any{"name": "A"}})
	r.collectEntitySeed("unknown-parent.json", map[string]any{"entityTypeKey": "other", "attributes": map[string]any{"name": "A"}})
	r.checkEntitySeeds()
	var got []string
	for _, i := range r.issues {
		got = append(got, i.File+i.Path)
	}
	if want := []string{"unnamed.json/attributes", "abstract.json/entityTypeKey"}; !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}

func TestADecisionTaskWithoutMappingsIsAWarning(t *testing.T) {
	plan := func(mappings string) []byte {
		return []byte(`<definitions xmlns="http://www.omg.org/spec/CMMN/20151109/MODEL" xmlns:flowable="http://flowable.org/cmmn">
  <case id="c"><casePlanModel id="p">
    <decisionTask id="route" isBlocking="true">` + mappings + `<decisionRefExpression>x.route</decisionRefExpression></decisionTask>
  </casePlanModel></case></definitions>`)
	}
	if problems := unmappedDecisions(plan("")); len(problems) != 1 || !strings.Contains(problems[0], "route has no flowable:in") || !strings.Contains(problems[0], "no flowable:out") {
		t.Fatal(problems)
	}
	mapped := `<extensionElements><flowable:in source="input.code" target="code"/><flowable:out source="owner" target="owner"/></extensionElements>`
	if problems := unmappedDecisions(plan(mapped)); len(problems) != 0 {
		t.Fatal(problems)
	}
}

func TestAModuleMustMatchItsPinInThePackageManifest(t *testing.T) {
	dir := example(t, "dashboard-package")
	if issues, err := contracts(t).Package(dir); err != nil || hasKeyword(issues, "composition") {
		t.Fatal(err, issues)
	}
	edit(t, filepath.Join(dir, "package-manifest.json"), func(v map[string]any) {
		v["modules"].([]any)[0].(map[string]any)["version"] = "9.9.9"
	})
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, i := range issues {
		if i.Keyword == "composition" && strings.Contains(i.Message, "at version 9.9.9") {
			found = true
		}
	}
	if !found {
		t.Fatal(issues)
	}
}

func hasKeyword(issues []Issue, keyword string) bool {
	for _, i := range issues {
		if i.Keyword == keyword {
			return true
		}
	}
	return false
}

func TestASpaceNavigationNeedsExactlyOnePinsItem(t *testing.T) {
	dir := example(t, "dashboard-package")
	if issues, err := contracts(t).Package(dir); err != nil || hasKeyword(issues, "navigation") {
		t.Fatal(err, issues)
	}
	spaces, _ := filepath.Glob(filepath.Join(dir, "modules/*/src/spaces/*.json"))
	if len(spaces) == 0 {
		t.Fatal("no space in the example")
	}
	edit(t, spaces[0], func(v map[string]any) {
		nav := v["navigation"].(map[string]any)
		var kept []any
		for _, item := range nav["items"].([]any) {
			if item.(map[string]any)["kind"] != "pins" {
				kept = append(kept, item)
			}
		}
		nav["items"] = kept
	})
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !hasKeyword(issues, "navigation") {
		t.Fatal(issues)
	}
}

func TestACmmnHumanTaskNeedsOneAssigneeOrGroup(t *testing.T) {
	plan := func(attrs string) []byte {
		return []byte(`<definitions xmlns="http://www.omg.org/spec/CMMN/20151109/MODEL" xmlns:flowable="http://flowable.org/cmmn">
  <case id="c"><casePlanModel id="p"><humanTask id="review" ` + attrs + ` flowable:formKey="review"/></casePlanModel></case></definitions>`)
	}
	for _, bad := range []string{``, `flowable:assignee="${actorUserId}" flowable:candidateGroups="x.reviewers"`, `flowable:candidateUsers="a" flowable:candidateGroups="x.reviewers"`} {
		if problems := humanTaskAssignments(plan(bad)); len(problems) != 1 || !strings.Contains(problems[0], "review needs exactly one") {
			t.Fatal(bad, problems)
		}
	}
	for _, good := range []string{`flowable:assignee="${actorUserId}"`, `flowable:candidateGroups="x.reviewers"`} {
		if problems := humanTaskAssignments(plan(good)); len(problems) != 0 {
			t.Fatal(good, problems)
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
	os.WriteFile(filepath.Join(secrets, "openai-api-key.json"), []byte(`{"key":"openai-api-key","name":"OpenAI key","type":"API_KEY"}`), 0o644)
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
