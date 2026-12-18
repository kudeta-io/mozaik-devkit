package check

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// invoices returns a copy of the invoice routing example and its module folder.
func invoices(t *testing.T) (string, string) {
	dir := example(t, "invoice-routing-package")
	return dir, filepath.Join(dir, "modules/invoices")
}

// declare adds a definition source to the invoices module and writes its files.
func declare(t *testing.T, module, key, folder string, files map[string]string) {
	t.Helper()
	edit(t, filepath.Join(module, "manifest.json"), func(v map[string]any) {
		v["definitions"].(map[string]any)[key] = folder
	})
	for name, content := range files {
		file := filepath.Join(module, folder, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(file), 0o755)
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// reported lists "file path keyword" of every issue, file relative to the module's src folder.
func reported(t *testing.T, dir string) []string {
	t.Helper()
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, i := range issues {
		found = append(found, strings.TrimPrefix(i.File, "modules/invoices/src/")+" "+i.Path+" "+i.Keyword)
	}
	return found
}

func expect(t *testing.T, found []string, want ...string) {
	t.Helper()
	have := map[string]bool{}
	for _, f := range found {
		have[f] = true
	}
	for _, w := range want {
		if !have[w] {
			t.Errorf("missing %q in\n%s", w, strings.Join(found, "\n"))
		}
	}
}

func TestAJdbcQueryListIsRefusedAsTheTenantDoes(t *testing.T) {
	dir, module := invoices(t)
	declare(t, module, "lists", "src/lists", map[string]string{
		"settings.json": `{}`,
		"projects.json": `{"id":"invoices.projects","label":"Projects","valueType":"STRING","mode":"JDBC_QUERY",
			"provider":{"connectionKey":"erp-db","query":"select id, name from projects","timeoutSeconds":5,
			"mapping":{"id":"$.id","label":"$.name"}},"cache":{"ttlSeconds":300,"maxRows":100,"staleIfError":true}}`,
	})
	expect(t, reported(t, dir), "lists/projects.json /mode lists.jdbc.unsupported")
}

func TestTaskWorkflowBindingsAreRefusedAsTheTenantDoes(t *testing.T) {
	dir, module := invoices(t)
	edit(t, filepath.Join(module, "src/task-definitions/approve-invoice.json"), func(v map[string]any) {
		v["workflowBindings"] = []any{map[string]any{"processKey": "p", "bpmnElementId": "review"}}
	})
	expect(t, reported(t, dir),
		"task-definitions/approve-invoice.json /workflowBindings taskDefinitions.workflowBindings.unsupported")
}

func TestIncompleteIntegrationItemsAreRefusedAsTheTenantDoes(t *testing.T) {
	dir, module := invoices(t)
	declare(t, module, "integrations", "src/integrations", map[string]string{
		"settings.json":                `{"apiVersion":"mozaik.kudeta.io/integrations/v1","kind":"IntegrationModule"}`,
		"connections/erp.json":         `{"key":"invoices.erp","name":"ERP","providerType":"HTTP"}`,
		"inbound-apis/hook.json":       `{"key":"invoices.hook","name":"Hook","url":{"method":"POST"}}`,
		"outbound-apis/post.json":      `{"key":"invoices.post","connectionKey":"invoices.gone"}`,
		"workflow-bindings/route.json": `{"processKey":"invoices.route"}`,
	})
	expect(t, reported(t, dir),
		"integrations/connections/erp.json /baseUrl integrations.item.incomplete",
		"integrations/inbound-apis/hook.json /url/path integrations.item.incomplete",
		"integrations/outbound-apis/post.json /name integrations.item.incomplete",
		"integrations/outbound-apis/post.json /connectionKey integrations.item.connection.unknown",
		"integrations/workflow-bindings/route.json /bindings integrations.item.incomplete")
}

func TestAnOutboundApiMayUseAConnectionOfAnotherModuleOrASource(t *testing.T) {
	dir, module := invoices(t)
	declare(t, module, "integrations", "src/integrations", map[string]string{
		"settings.json":           `{"apiVersion":"mozaik.kudeta.io/integrations/v1","kind":"IntegrationModule"}`,
		"outbound-apis/post.json": `{"key":"invoices.post","name":"Post","connectionKey":"invoices.erp"}`,
		"connections/erp.json":    `{"key":"invoices.erp","name":"ERP","providerType":"HTTP","baseUrl":"https://erp.example"}`,
	})
	for _, f := range reported(t, dir) {
		if strings.Contains(f, "integrations.") {
			t.Errorf("unexpected %s", f)
		}
	}
}

func TestAnUnsupportedSecretStrategyIsRefusedAsTheTenantDoes(t *testing.T) {
	dir, module := invoices(t)
	declare(t, module, "secrets", "src/secrets", map[string]string{
		"settings.json": `{"apiVersion":"mozaik.kudeta.io/secrets/v1","kind":"SecretsModule"}`,
		"erp.json":      `{"key":"invoices.erp-key","name":"ERP","type":"API_KEY","valueProvisioning":{"strategy":"INLINE_DEV_ONLY","plainText":"x"}}`,
		"ok.json":       `{"key":"invoices.ok-key","name":"OK","type":"API_KEY","valueProvisioning":{"strategy":"MANUAL"}}`,
	})
	found := reported(t, dir)
	expect(t, found, "secrets/erp.json /valueProvisioning/strategy secrets.valueProvisioning.strategy.unsupported")
	for _, f := range found {
		if strings.HasPrefix(f, "secrets/ok.json") {
			t.Errorf("unexpected %s", f)
		}
	}
}

func TestToolPolicyAllowedAgentsIsRefusedByTheSchema(t *testing.T) {
	dir, module := invoices(t)
	declare(t, module, "toolPolicy", "src/tool-policy", map[string]string{
		"settings.json": `{"apiVersion":"mozaik.kudeta.io/tool-policy/v1","kind":"ToolPolicyModule"}`,
		"read.json":     `{"name":"documents.read","enabled":true,"allowedAgents":["assistant"]}`,
	})
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range issues {
		if strings.HasSuffix(i.File, "tool-policy/read.json") && strings.Contains(i.Message, "allowedAgents") {
			return
		}
	}
	t.Fatalf("allowedAgents not reported: %+v", issues)
}

func TestAResolutionOutcomeOutsideVariablesIsRefusedAsTheTenantDoes(t *testing.T) {
	dir, module := invoices(t)
	edit(t, filepath.Join(module, "src/task-definitions/approve-invoice.json"), func(v map[string]any) {
		outcome := v["completion"].(map[string]any)["outcomes"].([]any)[0].(map[string]any)
		outcome["resolutionOutcome"] = "RETRY"
	})
	expect(t, reported(t, dir),
		"task-definitions/approve-invoice.json /completion/outcomes/0/resolutionOutcome taskDefinition.outcome.resolutionOutcome.misplaced")
}

func TestARoutingReviewTemplateNeedsRetryAndRejectAsTheTenantDoes(t *testing.T) {
	dir, module := invoices(t)
	// invoices.intake-review is the routing fallback: every outcome resolves to RETRY or REJECT.
	edit(t, filepath.Join(module, "src/task-definitions/intake-review.json"), func(v map[string]any) {
		outcome := v["completion"].(map[string]any)["outcomes"].([]any)[1].(map[string]any)
		outcome["variables"] = map[string]any{"resolutionOutcome": "DONE"}
	})
	expect(t, reported(t, dir),
		"task-definitions/intake-review.json /completion/outcomes/1/variables/resolutionOutcome routing.review.outcome.unsupported",
		"task-definitions/intake-review.json /completion/outcomes routing.review.outcomes.incomplete")
}

func TestSlaTemplatesAreCheckedAsTheTenantDoes(t *testing.T) {
	dir, module := invoices(t)
	edit(t, filepath.Join(module, "src/task-definitions/approve-invoice.json"), func(v map[string]any) {
		v["sla"] = map[string]any{"durationMinutes": 60, "actions": []any{
			map[string]any{"type": "CREATE_ESCALATION_TASK", "title": "Late: ${task.title}",
				"assigneeType": "GROUP", "assigneeGroupKey": "ops"},
			map[string]any{"type": "WORKFLOW_ACTION", "workflowActionKey": "platform.task.escalate",
				"businessKey": "${variables.invoiceId}",
				"input": map[string]any{"reason": "late ${task.title} (${ task.id })", "fixed": "sla",
					"nested": map[string]any{"key": "${task.id}"}, "odd": "${task.title} ${task"}},
		}}
	})
	var found []string
	for _, f := range reported(t, dir) {
		if strings.Contains(f, "sla.template") {
			found = append(found, f)
		}
	}
	want := []string{
		"task-definitions/approve-invoice.json /sla/actions/0/title taskDefinitions.sla.template.unsupported",
		"task-definitions/approve-invoice.json /sla/actions/1/businessKey taskDefinitions.sla.template.unknown",
		"task-definitions/approve-invoice.json /sla/actions/1/input/nested/key taskDefinitions.sla.template.unsupported",
		"task-definitions/approve-invoice.json /sla/actions/1/input/odd taskDefinitions.sla.template.unknown",
	}
	slices.Sort(found)
	if !slices.Equal(found, want) {
		t.Errorf("found\n%s\nwant\n%s", strings.Join(found, "\n"), strings.Join(want, "\n"))
	}
}

// The tenant's list, read from its source when the monorepo is checked out (not in the mirror).
func TestSlaTaskFieldsMatchTheTenant(t *testing.T) {
	_, here, _, _ := runtime.Caller(0)
	source := filepath.Join(filepath.Dir(here), "../../../../core/mozaik-modules/mozaik-tenant-package/src/main/java/ch/zebra/mozaik2/tenantpackage/validation/TaskSlaTemplateValidation.java")
	data, err := os.ReadFile(source)
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("tenant source not checked out")
	} else if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)TASK_FIELDS\s*=\s*Set\.of\((.*?)\);`).FindSubmatch(data)
	if block == nil {
		t.Fatal("TASK_FIELDS not found in " + source)
	}
	var fields []string
	for _, m := range regexp.MustCompile(`"([^"]+)"`).FindAllSubmatch(block[1], -1) {
		fields = append(fields, string(m[1]))
	}
	slices.Sort(fields)
	if !slices.Equal(fields, slaTaskFields) {
		t.Errorf("slaTaskFields %v, tenant %v", slaTaskFields, fields)
	}
}

func TestAnUnqualifiedDecisionKeyIsRefusedAsTheTenantDoes(t *testing.T) {
	dir, module := invoices(t)
	edit(t, filepath.Join(module, "src/decisions/definitions/dispatch.json"), func(v map[string]any) {
		v["decisionKey"] = "dispatch"
	})
	edit(t, filepath.Join(module, "src/task-definitions/book-invoice.json"), func(v map[string]any) {
		v["key"] = "invoices."
	})
	found := reported(t, dir)
	expect(t, found,
		"decisions/definitions/dispatch.json /decisionKey namespace.definition.unqualified",
		"task-definitions/book-invoice.json /key namespace.definition.unqualified")
	for _, f := range found {
		if strings.HasSuffix(f, "namespace.definition.unqualified") && strings.Contains(f, "intervention") {
			t.Errorf("a qualified key was refused: %s", f)
		}
	}
}

func TestADocumentViewerWithoutASubjectIsRefusedAsTheTenantDoes(t *testing.T) {
	dir, module := invoices(t)
	edit(t, filepath.Join(module, "src/task-definitions/intake-review.json"), func(v map[string]any) {
		delete(v["subject"].(map[string]any), "objectId")
		delete(v["subject"].(map[string]any), "required")
	})
	expect(t, reported(t, dir),
		"task-definitions/intake-review.json /presentation/viewer taskDefinitions.presentation.subject.missing")
}

func TestNamespacedIdentitiesMatchTheTenant(t *testing.T) {
	_, here, _, _ := runtime.Caller(0)
	validation := filepath.Join(filepath.Dir(here), "../../../../core/mozaik-modules/mozaik-tenant-package/src/main/java/ch/zebra/mozaik2/tenantpackage")
	data, err := os.ReadFile(filepath.Join(validation, "validation/PackageNamespaceValidation.java"))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("tenant source not checked out")
	} else if err != nil {
		t.Fatal(err)
	}
	tenant := map[string]map[string][]string{}
	put := func(concept, collection, field string) {
		if tenant[concept] == nil {
			tenant[concept] = map[string][]string{}
		}
		tenant[concept][collection] = append(tenant[concept][collection], field)
	}
	block := regexp.MustCompile(`(?s)COLLECTIONS =\s*Map\.ofEntries\((.*?)\);`).FindSubmatch(data)
	if block == nil {
		t.Fatal("COLLECTIONS not found in PackageNamespaceValidation.java")
	}
	entry := regexp.MustCompile(`(?s)Map\.entry\(\s*"([^"]+)",\s*List\.of\((.*?)\)\)`)
	collection := regexp.MustCompile(`(keyed|identified)\("([^"]+)"|new Collection\("([^"]+)", "([^"]+)"`)
	for _, e := range entry.FindAllSubmatch(block[1], -1) {
		for _, c := range collection.FindAllSubmatch(e[2], -1) {
			switch string(c[1]) {
			case "keyed":
				put(string(e[1]), string(c[2]), "key")
			case "identified":
				put(string(e[1]), string(c[2]), "id")
			default:
				put(string(e[1]), string(c[3]), string(c[4]))
			}
		}
	}
	// Indexed collections are qualified by IndexedDefinitions.identity.
	indexed, err := os.ReadFile(filepath.Join(validation, "io/IndexedDefinitions.java"))
	if err != nil {
		t.Fatal(err)
	}
	indexes := regexp.MustCompile(`(?s)COLLECTIONS =\s*Map\.of\((.*?)\);`).FindSubmatch(indexed)
	if indexes == nil {
		t.Fatal("COLLECTIONS not found in IndexedDefinitions.java")
	}
	for _, e := range regexp.MustCompile(`(?s)"([^"]+)",\s*Set\.of\((.*?)\)`).FindAllSubmatch(indexes[1], -1) {
		for _, c := range regexp.MustCompile(`"([^"]+)"`).FindAllSubmatch(e[2], -1) {
			field := "key"
			if string(e[1]) == "integrations" && string(c[1]) == "workflowBindings" {
				field = "processKey"
			}
			put(string(e[1]), string(c[1]), field)
		}
	}
	if len(tenant) != len(namespacedIdentities) {
		t.Errorf("namespacedIdentities has %d concepts, the tenant %d", len(namespacedIdentities), len(tenant))
	}
	for concept, collections := range tenant {
		for name, fields := range collections {
			if !slices.Equal(fields, namespacedIdentities[concept][name]) {
				t.Errorf("%s/%s: namespacedIdentities %v, tenant %v", concept, name, namespacedIdentities[concept][name], fields)
			}
		}
		if len(collections) != len(namespacedIdentities[concept]) {
			t.Errorf("%s: namespacedIdentities %v, tenant %v", concept, namespacedIdentities[concept], collections)
		}
	}
}

// generation declares a document generation whose draft carries review questions at /questions;
// change edits its definition first.
func generation(t *testing.T, change func(v map[string]any)) []string {
	t.Helper()
	dir, module := invoices(t)
	definition := map[string]any{}
	if err := json.Unmarshal([]byte(`{"key":"invoices.offer","name":"Offer","processKey":"invoices.offer",
		"inputSchema":{"type":"object"},
		"draftSchema":{"type":"object","properties":{"body":{"type":"string"},"questions":{"type":"array",
			"items":{"type":"object","additionalProperties":false,
				"required":["id","title","question","required","kind"],
				"properties":{"id":{"type":"string"},"title":{"type":"string"},"question":{"type":"string"},
					"required":{"type":"boolean"},"kind":{"type":"string","enum":["singleChoice","text"]},
					"options":{"type":"array","items":{"type":"object"}}}}}}},
		"template":{"title":"Offer","blocks":[{"label":"Body","path":"/draft/body"}]},
		"reviewFields":[{"path":"/body","label":"Body"}],
		"workspace":{"questions":{"path":"/questions","submitActionKey":"recheck"},
			"actions":[{"key":"recheck","label":"Recheck","command":"completeReview"},
				{"key":"approve","label":"Approve","command":"approveRevision"}]}}`), &definition); err != nil {
		t.Fatal(err)
	}
	if change != nil {
		change(definition)
	}
	data, _ := json.Marshal(definition)
	declare(t, module, "documentGenerations", "src/document-generations", map[string]string{"offer.json": string(data)})
	var found []string
	for _, issue := range reported(t, dir) {
		if strings.HasSuffix(issue, " generation.contract.invalid") {
			found = append(found, issue)
		}
	}
	return found
}

func TestGenerationQuestionSourcesAreCheckedAsTheTenantDoes(t *testing.T) {
	if found := generation(t, nil); len(found) > 0 {
		t.Fatalf("a strict question array is accepted, got %v", found)
	}
	questions := func(v map[string]any) map[string]any {
		return member(v, "draftSchema", "properties", "questions", "items", "properties").(map[string]any)
	}
	const path = "document-generations/offer.json /workspace/questions/path generation.contract.invalid"
	for name, change := range map[string]func(map[string]any){
		"unknown path": func(v map[string]any) {
			member(v, "workspace", "questions").(map[string]any)["path"] = "/missing"
		},
		"not an array": func(v map[string]any) {
			member(v, "draftSchema", "properties").(map[string]any)["questions"] = map[string]any{"type": "object"}
		},
		"required not boolean": func(v map[string]any) { questions(v)["required"] = map[string]any{"type": "string"} },
		"unknown field":        func(v map[string]any) { questions(v)["priority"] = map[string]any{"type": "string"} },
	} {
		if found := generation(t, change); !slices.Equal(found, []string{path}) {
			t.Errorf("%s: want %q, got %v", name, path, found)
		}
	}
	found := generation(t, func(v map[string]any) {
		member(v, "workspace", "questions").(map[string]any)["submitActionKey"] = "approve"
	})
	want := "document-generations/offer.json /workspace/questions/submitActionKey generation.contract.invalid"
	if !slices.Equal(found, []string{want}) {
		t.Errorf("submit action: want %q, got %v", want, found)
	}
}
