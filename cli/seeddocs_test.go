package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

// docTenant answers document import calls as a tenant: it keeps its imports by key, asks for the
// content of versions it does not hold, and commits at once.
type docTenant struct {
	// statusErrors are returned, one per call, before the status.
	statusErrors []error
	// contentErrors are returned, one per call, before an upload is taken.
	contentErrors []error
	mu            sync.Mutex
	*recorder
	imports  []tenant.DocumentImportStatus
	declared []tenant.DocumentImportDeclare
	uploads  map[string][]byte
	held     map[string]bool // sha256 the tenant holds
	// items holds each import's documents and their status, as the tenant keeps them.
	items  map[string]map[string]string
	reject string // an externalId the tenant refuses
	// declareError is returned by the next declaration instead of its result.
	declareError error
}

func (d *docTenant) DocumentImportBegin(r tenant.DocumentImportBegin) (tenant.DocumentImportStatus, error) {
	for _, imp := range d.imports {
		if imp.ImportKey == r.ImportKey {
			return imp, nil
		}
	}
	imp := tenant.DocumentImportStatus{ID: fmt.Sprintf("imp-%d", len(d.imports)), ImportKey: r.ImportKey,
		SourceSystem: r.SourceSystem, Label: r.Label, Status: "OPEN"}
	d.imports = append(d.imports, imp)
	return imp, nil
}

func (d *docTenant) DocumentImports(prefix string, _ int) ([]tenant.DocumentImportStatus, error) {
	var out []tenant.DocumentImportStatus
	for i := len(d.imports) - 1; i >= 0; i-- {
		if strings.HasPrefix(d.imports[i].ImportKey, prefix) {
			out = append(out, d.imports[i])
		}
	}
	return out, nil
}

func (d *docTenant) DocumentImportDeclare(id string, r tenant.DocumentImportDeclare) (tenant.DocumentImportDeclared, error) {
	if err := d.declareError; err != nil {
		d.declareError = nil
		return tenant.DocumentImportDeclared{}, err
	}
	d.declared = append(d.declared, r)
	var result tenant.DocumentImportDeclared
	for _, item := range r.Items {
		externalID := item["externalId"].(string)
		if externalID == d.reject {
			result.Items = append(result.Items, tenant.DocumentImportItemResult{ExternalID: externalID, Status: "REJECTED",
				Problems: []tenant.DocumentImportProblem{{Path: "/documentTypeKey", Code: "IMPORT_TYPE_UNKNOWN", Message: "no such type"}}})
			continue
		}
		if d.items == nil {
			d.items = map[string]map[string]string{}
		}
		if d.items[id] == nil {
			d.items[id] = map[string]string{}
		}
		if d.items[id][externalID] != "COMMITTED" {
			d.items[id][externalID] = "DECLARED"
		}
		res := tenant.DocumentImportItemResult{ExternalID: externalID, Status: "DECLARED"}
		for n, v := range item["versions"].([]any) {
			sha := v.(map[string]any)["sha256"].(string)
			res.Versions = append(res.Versions, tenant.DocumentImportVersion{VersionNo: n + 1, ContentNeeded: !d.held[sha],
				UploadURL: fmt.Sprintf("/api/v1/document-imports/%s/versions/%s-%d/content", id, externalID, n+1)})
		}
		result.Items = append(result.Items, res)
	}
	return result, nil
}

func (d *docTenant) DocumentImportContent(url string, body []byte) error {
	d.mu.Lock() // the CLI sends files in parallel
	defer d.mu.Unlock()
	if len(d.contentErrors) > 0 {
		err := d.contentErrors[0]
		d.contentErrors = d.contentErrors[1:]
		return err
	}
	d.uploads[url] = body
	return nil
}

func (d *docTenant) DocumentImportCommit(id string) (tenant.DocumentImportStatus, error) {
	for i := range d.imports {
		if d.imports[i].ID == id {
			at := "2026-12-09T15:00:00Z"
			d.imports[i].Status = "COMMITTED"
			d.imports[i].CommittedAt = &at
			for externalID := range d.items[id] { // a commit retries what failed
				d.items[id][externalID] = "COMMITTED"
			}
			d.imports[i].Counts.Items = len(d.items[id])
			d.imports[i].Counts.Committed = len(d.items[id])
			d.imports[i].Counts.Failed = 0
			return d.imports[i], nil
		}
	}
	return tenant.DocumentImportStatus{}, fmt.Errorf("no import %s", id)
}

func (d *docTenant) DocumentImportStatus(id string) (tenant.DocumentImportStatus, error) {
	if len(d.statusErrors) > 0 {
		err := d.statusErrors[0]
		d.statusErrors = d.statusErrors[1:]
		return tenant.DocumentImportStatus{}, err
	}
	for _, imp := range d.imports {
		if imp.ID == id {
			return imp, nil
		}
	}
	return tenant.DocumentImportStatus{}, fmt.Errorf("no import %s", id)
}

func (d *docTenant) DocumentImportItems(id, status string, offset, limit int) ([]tenant.DocumentImportItem, error) {
	var ids []string
	for externalID, s := range d.items[id] {
		if status == "" || s == status {
			ids = append(ids, externalID)
		}
	}
	sort.Strings(ids)
	var out []tenant.DocumentImportItem
	for i := offset; i < len(ids) && i < offset+limit; i++ {
		out = append(out, tenant.DocumentImportItem{ExternalID: ids[i], Status: d.items[id][ids[i]]})
	}
	return out, nil
}

// docProject is a project whose package declares document type base.letter and whose seed names the
// document set library in data/library: two letters, one with two versions, filed in a dossier
// the set declares.
func docProject(t *testing.T, a app, mode string) string {
	t.Helper()
	project := filepath.Join(t.TempDir(), "example")
	if err := a.run([]string{"init", project}); err != nil {
		t.Fatal(err)
	}
	in(t, project)
	module := filepath.Join(project, "configurations/default/modules/base")
	manifest, _ := os.ReadFile(filepath.Join(module, "manifest.json"))
	doc, _ := ojson.ParseObject(manifest)
	doc.Object("definitions").Set("documentTypes", "src/document-types")
	writeJSON(filepath.Join(module, "manifest.json"), doc)
	writeJSON(filepath.Join(module, "src/document-types/letter.json"), map[string]any{"key": "base.letter", "label": "Letter", "fields": []any{}})
	data := filepath.Join(project, "data/library")
	os.MkdirAll(filepath.Join(data, "files"), 0o755)
	os.WriteFile(filepath.Join(data, "files/a.md"), []byte("# A\n"), 0o644)
	os.WriteFile(filepath.Join(data, "files/b-1.md"), []byte("# B, first\n"), 0o644)
	os.WriteFile(filepath.Join(data, "files/b-2.md"), []byte("# B, second\n"), 0o644)
	os.WriteFile(filepath.Join(data, "documents.jsonl"), []byte(
		`{"file": "files/a.md", "documentTypeKey": "base.letter", "dossierKeys": ["library"], "original": {"createdAt": "2019-03-02T10:00:00Z"}}`+"\n"+
			"# a comment\n"+
			`{"externalId": "b", "documentTypeKey": "base.letter", "versions": [{"file": "files/b-1.md"}, {"file": "files/b-2.md", "text": {"pages": ["B"]}}], "stages": {"mode": "none"}}`+"\n"), 0o644)
	writeJSON(filepath.Join(data, "dossiers.json"), []any{map[string]any{"key": "library", "title": "Library"}})
	p, err := a.loadProject("")
	if err != nil {
		t.Fatal(err)
	}
	p.config.Set("seed", map[string]any{"documents": map[string]any{"library": map[string]any{"from": "data/library", "mode": mode}}})
	p.rememberTenant("https://api.example.test/api/v1", "349b6781-b78e-4a89-8dd3-8876a7b0ed24", "")
	return project
}

func docHarness(t *testing.T, mode string) (app, *strings.Builder, *docTenant) {
	a, _, _, r := harness(t)
	d := &docTenant{recorder: r, uploads: map[string][]byte{}, held: map[string]bool{}}
	a.tenant = func(string, string) tenant.Activator { return d }
	docProject(t, a, mode)
	var b strings.Builder
	a.out = &b
	return a, &b, d
}

func TestSeedImportsADocumentSetOnceAndThenSendsNothing(t *testing.T) {
	a, out, d := docHarness(t, "replace")
	if err := a.run([]string{"seed", "v2", "--dry-run"}); err != nil || len(d.imports) != 0 ||
		!strings.Contains(out.String(), "documents library (replace, from data/library):\n  + would import 2 document(s) and 1 dossier(s)") {
		t.Fatal("a dry run reports the set and sends nothing", err, out.String())
	}

	out.Reset()
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil || len(d.imports) != 1 || len(d.declared) != 1 {
		t.Fatal(err, out.String(), d.imports)
	}
	if !strings.Contains(out.String(), "documents library (replace, from data/library): imported, 2 created or updated") {
		t.Fatal(out.String())
	}
	imp := d.imports[0]
	if !strings.HasPrefix(imp.ImportKey, "seed-docs-") || imp.SourceSystem != "seed" || len(imp.ImportKey) > 128 {
		t.Fatal("the key names the set and its content", imp)
	}
	declared := d.declared[0]
	if len(declared.Dossiers) != 1 || declared.Dossiers[0]["key"] != "library" {
		t.Fatal("the set's dossiers are declared with its documents", declared.Dossiers)
	}
	a1, b := declared.Items[0], declared.Items[1]
	if a1["externalId"] != "library/files/a.md" || a1["name"] != "a.md" || a1["file"] != nil || a1["dossierKeys"] != nil {
		t.Fatal("an item without externalId is named by its file, within the set", a1)
	}
	if rel, _ := a1["relations"].(map[string]any); rel == nil || fmt.Sprint(rel["dossierKeys"]) != "[library]" {
		t.Fatal("dossierKeys go to relations", a1)
	}
	if stages, _ := a1["stages"].(map[string]any); stages["mode"] != "fill-gaps" {
		t.Fatal("a document without stages gets the set's", a1["stages"])
	}
	versions := b["versions"].([]any)
	v2 := versions[1].(map[string]any)
	if b["externalId"] != "library/b" || len(versions) != 2 || v2["mimeType"] != "text/markdown" || v2["sizeBytes"] != int64(len("# B, second\n")) ||
		v2["text"] == nil || v2["file"] != nil || b["stages"].(map[string]any)["mode"] != "none" {
		t.Fatal("versions carry checksum, size, type and their own fields", b)
	}
	if len(d.uploads) != 3 || string(d.uploads["/api/v1/document-imports/imp-0/versions/library/b-2/content"]) != "# B, second\n" {
		t.Fatal("each version's content goes to its upload address", d.uploads)
	}

	out.Reset()
	if err := a.run([]string{"seed", "v2", "--dry-run", "--json"}); err != nil || len(d.imports) != 1 {
		t.Fatal(err, out.String())
	}
	var result struct {
		Documents []struct{ Set, Action string } `json:"documents"`
	}
	if err := json.Unmarshal([]byte(out.String()), &result); err != nil || len(result.Documents) != 1 || result.Documents[0].Action != "unchanged" {
		t.Fatal("the committed import of this content leaves the set unchanged", err, out.String())
	}

	// A changed file is a new import of the set, which the tenant applies as updates; content it
	// holds is not sent again.
	for _, v := range declared.Items {
		for _, version := range v["versions"].([]any) {
			d.held[version.(map[string]any)["sha256"].(string)] = true
		}
	}
	os.WriteFile("data/library/files/a.md", []byte("# A, changed\n"), 0o644)
	out.Reset()
	if err := a.run([]string{"seed", "v2", "--dry-run"}); err != nil || !strings.Contains(out.String(), "~ the set changed") {
		t.Fatal(err, out.String())
	}
	d.uploads = map[string][]byte{}
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil || len(d.imports) != 2 || len(d.uploads) != 1 {
		t.Fatal(err, out.String(), d.uploads)
	}
}

func TestSeedOnceImportsASetOnlyOnce(t *testing.T) {
	a, out, d := docHarness(t, "once")
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil || len(d.imports) != 1 {
		t.Fatal(err, out.String())
	}
	os.WriteFile("data/library/files/a.md", []byte("# A, changed\n"), 0o644)
	out.Reset()
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil || len(d.imports) != 1 ||
		!strings.Contains(out.String(), "skipped, imported before (mode once)") {
		t.Fatal(err, out.String())
	}
}

func TestSeedReportsDocumentsTheTenantRefuses(t *testing.T) {
	a, out, d := docHarness(t, "replace")
	d.reject = "library/b"
	err := a.run([]string{"seed", "v2", "--yes"})
	if err == nil || !strings.Contains(err.Error(), "library/b (documents.jsonl line 3): IMPORT_TYPE_UNKNOWN /documentTypeKey no such type") ||
		d.imports[0].Status != "OPEN" {
		t.Fatal("a refused document stops the import before its commit", err, out.String())
	}
}

func TestSeedNamesTheDocumentOfABatchTheTenantRefuses(t *testing.T) {
	a, out, d := docHarness(t, "replace")
	d.declareError = &tenant.Error{Status: 400, Message: "Declaring documents failed (HTTP 400): " +
		"Field items[1].versions[0].original.author must be an object."}
	err := a.run([]string{"seed", "v2", "--yes"})
	if err == nil || !strings.Contains(err.Error(), "items[1].versions[0].original.author must be an object.\n"+
		"  the document is library/b (documents.jsonl line 3)") {
		t.Fatal("the refusal names the document by its id and line", err, out.String())
	}
}

func TestValidateChecksTheShapeOfDocumentFields(t *testing.T) {
	a, out, _ := docHarness(t, "replace")
	os.WriteFile("data/library/documents.jsonl", []byte(
		`{"file": "files/a.md", "original": {"createdBy": "Ana", "modifiedBy": {"id": "u-1", "mail": "x"}}, "metadata": []}`+"\n"+
			`{"versions": [{"file": "files/b-1.md", "original": {"author": "Ana Muster", "label": 2}, "text": {"pages": [1]}}]}`+"\n"+
			`{"file": "files/b-2.md", "history": [{"at": "2019-03-05T08:00:00Z", "actor": "B. Beispiel"}], "taxonomyKeys": "a"}`+"\n"+
			`{"versions": [{"file": "files/b-1.md", "original": {"author": {"id": "u-1", "name": "Ana Muster"}}}], "original": {"createdBy": {"id": "u-1", "name": null}}}`+"\n"), 0o644)
	err := a.run([]string{"validate", "--local"})
	for _, want := range []string{
		`line 1: metadata must be an object`,
		`line 1: original.createdBy must be an object {"id", "name"}`,
		`line 1: original.modifiedBy: unknown field mail (an actor has id, name)`,
		`line 2: versions[0].original.author must be an object {"id", "name"}`,
		`line 2: versions[0].original.label must be a text`,
		`line 2: versions[0].text.pages[0] must be a text`,
		`line 3: taxonomyKeys must be a list`,
		`line 3: history[0].actor must be an object {"id", "name"}`,
	} {
		if err == nil || !strings.Contains(out.String(), want) {
			t.Fatal(want, err, out.String())
		}
	}
	if strings.Contains(out.String(), "line 4") {
		t.Fatal("an author given as {id, name} is valid", out.String())
	}
}

func TestValidateChecksDocumentSets(t *testing.T) {
	a, out, _ := docHarness(t, "replace")
	if err := a.run([]string{"validate", "--local"}); err != nil {
		t.Fatal("a set whose files and types are there is valid", err, out.String())
	}
	os.WriteFile("data/library/documents.jsonl", []byte(
		`{"file": "files/a.md", "documentTypeKey": "invoice"}`+"\n"+
			`{"file": "files/none.md", "colour": "red"}`+"\n"+
			`{"externalId": "x", "file": "files/a.md"}`+"\n"+
			`{"externalId": "x", "file": "files/b-1.md"}`+"\n"), 0o644)
	out.Reset()
	err := a.run([]string{"validate", "--local"})
	for _, want := range []string{
		"/configurations/default/seed/documents/library data/library/documents.jsonl line 1: the package declares no document type invoice",
		"line 2: unknown field colour",
		"line 2: no file files/none.md",
		"line 4: externalId library/x is also on line 3",
	} {
		if err == nil || !strings.Contains(out.String(), want) {
			t.Fatal(want, err, out.String())
		}
	}
}

func TestDocumentsImportUsesTheSystemsIds(t *testing.T) {
	a, out, d := docHarness(t, "replace")
	if err := a.run([]string{"documents", "import", "data/library", "--system", "Bad System"}); err == nil {
		t.Fatal("the system is checked")
	}
	if err := a.run([]string{"documents", "import", "data/library", "--system", "dms", "--plan"}); err != nil || len(d.imports) != 0 ||
		!strings.Contains(out.String(), "+ would import 2 document(s)") {
		t.Fatal(err, out.String())
	}
	if err := a.run([]string{"documents", "import", "data/library", "--system", "dms", "--yes"}); err != nil || len(d.imports) != 1 {
		t.Fatal(err, out.String())
	}
	if imp := d.imports[0]; imp.SourceSystem != "dms" || !strings.HasPrefix(imp.ImportKey, "import-") || imp.Label != "Import library" ||
		d.declared[0].Items[1]["externalId"] != "b" {
		t.Fatal("a migration keeps the source's ids", imp, d.declared[0].Items[1]["externalId"])
	}
	out.Reset()
	if err := a.run([]string{"documents", "import", "data/library", "--system", "dms", "--yes"}); err != nil || len(d.imports) != 1 ||
		!strings.Contains(out.String(), "unchanged (2 documents)") {
		t.Fatal(err, out.String())
	}
}

func TestAwaitingACommitWaitsForATenantAPIThatRollsButNotForARefusal(t *testing.T) {
	defer func(poll time.Duration) { documentsPoll = poll }(documentsPoll)
	documentsPoll = time.Millisecond
	unavailable := &tenant.Error{Message: "Reading the document import failed (HTTP 503)", Status: 503}
	d := &docTenant{imports: []tenant.DocumentImportStatus{{ID: "i1", Status: "COMMITTED"}},
		statusErrors: []error{unavailable, unavailable}}
	status, err := app{err: io.Discard}.awaitDocuments(d, "i1", "set", true)
	if err != nil || status.Status != "COMMITTED" {
		t.Fatalf("status %q, error %v", status.Status, err)
	}
	refused := &tenant.Error{Message: "Reading the document import failed (HTTP 403)", Status: 403}
	d.statusErrors = []error{refused}
	if _, err := (app{err: io.Discard}).awaitDocuments(d, "i1", "set", true); err != refused {
		t.Fatalf("error %v, want the refusal", err)
	}
}

func TestAnUploadIsSentAgainWhileTheTenantAPIIsUnavailableButNotAfterARefusal(t *testing.T) {
	defer func(retry time.Duration) { documentsRetry = retry }(documentsRetry)
	documentsRetry = time.Millisecond
	unavailable := &tenant.Error{Message: "Sending document content failed (HTTP 503)", Status: 503}
	d := &docTenant{uploads: map[string][]byte{}, contentErrors: []error{unavailable, unavailable}}
	if err := sendOne(d, "u1", []byte("x")); err != nil || string(d.uploads["u1"]) != "x" {
		t.Fatalf("error %v, uploads %v", err, d.uploads)
	}
	refused := &tenant.Error{Message: "Sending document content failed (HTTP 409)", Status: 409}
	d.contentErrors = []error{refused}
	if err := sendOne(d, "u2", []byte("y")); err != refused || d.uploads["u2"] != nil {
		t.Fatalf("error %v, want the refusal and nothing stored", err)
	}
}

// #546: a rerun says what it did, not the import's totals of every run.
func TestARerunReportsWhatItDidBesideTheImportsTotals(t *testing.T) {
	a, out, d := docHarness(t, "replace")
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil {
		t.Fatal(err, out.String())
	}
	if strings.Contains(out.String(), "the import holds") {
		t.Fatal("a first run reports only what it did", out.String())
	}
	// The import ended with one of its two documents failed.
	d.imports[0].Status = "FAILED"
	d.imports[0].Counts = tenant.DocumentImportCounts{Items: 2, Committed: 1, Failed: 1}
	failed := failOne(d)
	calls := len(d.declared)

	out.Reset()
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil {
		t.Fatal(err, out.String())
	}
	if !strings.Contains(out.String(), "imported, 1 created or updated, 0 unchanged, 0 failed\n") ||
		!strings.Contains(out.String(), "the import holds 2 document(s): 2 created or updated, 0 unchanged (earlier runs included)") {
		t.Fatal(out.String())
	}
	// Only the failed document was declared again; the committed one was not sent.
	if len(d.declared) != calls+1 || len(d.declared[calls].Items) != 1 || d.declared[calls].Items[0]["externalId"] != failed {
		t.Fatalf("a rerun declared more than the failed document: %+v", d.declared[calls:])
	}
}

// failOne marks the first document of the first import FAILED and returns its id.
func failOne(d *docTenant) string {
	var ids []string
	for externalID := range d.items[d.imports[0].ID] {
		ids = append(ids, externalID)
	}
	sort.Strings(ids)
	d.items[d.imports[0].ID][ids[0]] = "FAILED"
	return ids[0]
}

func TestARerunOfAnImportThatDidNotHoldEveryDocumentDeclaresThemAll(t *testing.T) {
	a, out, d := docHarness(t, "replace")
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil {
		t.Fatal(err, out.String())
	}
	// The first run stopped while declaring: the import holds one of the two documents.
	id := d.imports[0].ID
	failed := failOne(d)
	for externalID := range d.items[id] {
		if externalID != failed {
			delete(d.items[id], externalID)
		}
	}
	d.imports[0].Status = "OPEN"
	d.imports[0].Counts = tenant.DocumentImportCounts{Items: 1, Failed: 1}
	calls := len(d.declared)
	out.Reset()
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil {
		t.Fatal(err, out.String())
	}
	if len(d.declared) != calls+1 || len(d.declared[calls].Items) != 2 {
		t.Fatalf("an incomplete import was not declared again in full: %+v", d.declared[calls:])
	}
}

func TestARerunWithNothingLeftToDeclareOnlyCommits(t *testing.T) {
	a, out, d := docHarness(t, "replace")
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil {
		t.Fatal(err, out.String())
	}
	// Every document committed, but the import itself did not record the end of its commit.
	d.imports[0].Status = "OPEN"
	calls := len(d.declared)
	out.Reset()
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil {
		t.Fatal(err, out.String())
	}
	if len(d.declared) != calls || d.imports[0].Status != "COMMITTED" {
		t.Fatalf("declared %d time(s) again, import %s", len(d.declared)-calls, d.imports[0].Status)
	}
}
