package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

// datasetTenant records dataset calls; batches named in fail come back FAILED with one error.
type datasetTenant struct {
	*recorder
	begun   []tenant.ImportRequest
	batches [][]byte
	types   []string
	commits int
	// background makes the commit go to a worker, COMMITTING for that many status reads;
	// commitError is what the worker then reports instead of committing.
	background  int
	polls       int
	commitError string
	status      string // what ImportBegin returns
	imports     []tenant.ImportStatus
	fail        map[int]tenant.RowError
	sql         string
	params      map[string]any
	rowLimit    int
}

func (d *datasetTenant) DatasetList() ([]tenant.DatasetInfo, error) {
	return []tenant.DatasetInfo{{Key: "pilotage", Tables: []tenant.TableInfo{{Name: "tasks", RowCount: 12, Status: "READY"}}}}, nil
}
func (d *datasetTenant) DatasetTable(dataset, table string) (tenant.TableInfo, error) {
	return tenant.TableInfo{Dataset: dataset, Name: table, RowCount: 12, Key: []string{"id"}, Status: "READY"}, nil
}
func (d *datasetTenant) DatasetSQL(sql string, params map[string]any, rowLimit int) (tenant.QueryResult, error) {
	d.sql, d.params, d.rowLimit = sql, params, rowLimit
	r := tenant.QueryResult{Rows: [][]any{{"a\tb", 3.0, nil}}, RowCount: 1, Truncated: true}
	r.Columns = append(r.Columns, struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}{"x", "STRING"}, struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}{"n", "LONG"}, struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}{"z", "STRING"})
	return r, nil
}
func (d *datasetTenant) DatasetNamed(dataset, name string, params map[string]any, rowLimit int) (tenant.QueryResult, error) {
	return d.DatasetSQL(dataset+"."+name, params, rowLimit)
}
func (d *datasetTenant) ImportBegin(_, _ string, request tenant.ImportRequest) (tenant.ImportStatus, error) {
	d.begun = append(d.begun, request)
	status := d.status
	if status == "" || len(d.begun) > 1 {
		status = "OPEN"
	}
	return tenant.ImportStatus{ID: "imp", Status: status, Dataset: "pilotage", Table: "tasks", Raw: []byte(`{}`)}, nil
}
func (d *datasetTenant) ImportBatch(_ string, seq int, contentType string, body []byte) (tenant.BatchResult, error) {
	d.batches = append(d.batches, body)
	d.types = append(d.types, contentType)
	if e, ok := d.fail[seq]; ok {
		return tenant.BatchResult{Status: "FAILED", Rejected: 1, Errors: []tenant.RowError{e}}, nil
	}
	return tenant.BatchResult{Status: "OPEN"}, nil
}
func (d *datasetTenant) ImportCommit(string) (tenant.ImportStatus, error) {
	d.commits++
	if d.background > 0 {
		return tenant.ImportStatus{ID: "imp", Dataset: "pilotage", Table: "tasks", Status: "COMMITTING", Received: 3, Raw: []byte(`{}`)}, nil
	}
	return tenant.ImportStatus{Dataset: "pilotage", Table: "tasks", Status: "COMMITTED", Received: 3, Inserted: 3, Raw: []byte(`{}`)}, nil
}
func (d *datasetTenant) ImportStatus(string) (tenant.ImportStatus, error) {
	d.polls++
	if d.background > d.polls {
		return tenant.ImportStatus{ID: "imp", Dataset: "pilotage", Table: "tasks", Status: "COMMITTING", Received: 3, Raw: []byte(`{}`)}, nil
	}
	if d.commitError != "" {
		e := d.commitError
		return tenant.ImportStatus{ID: "imp", Dataset: "pilotage", Table: "tasks", Status: "COMMITTING", Received: 3, CommitError: &e, Raw: []byte(`{}`)}, nil
	}
	return tenant.ImportStatus{ID: "imp", Dataset: "pilotage", Table: "tasks", Status: "COMMITTED", Received: 3, Inserted: 3, Raw: []byte(`{}`)}, nil
}
func (d *datasetTenant) ImportAbort(string) (tenant.ImportStatus, error) {
	return tenant.ImportStatus{}, nil
}
func (d *datasetTenant) Imports(string, string, int) ([]tenant.ImportStatus, error) {
	return d.imports, nil
}

func datasetHarness(t *testing.T) (app, *strings.Builder, *datasetTenant) {
	a, out, _, r := harness(t)
	d := &datasetTenant{recorder: r}
	a.tenant = func(string, string) tenant.Activator { return d }
	project := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", project})
	in(t, project)
	p, _ := a.loadProject("")
	p.rememberTenant("https://api.example.test/api/v1", "349b6781-b78e-4a89-8dd3-8876a7b0ed24", "")
	var b strings.Builder
	_ = out
	a.out = &b
	return a, &b, d
}

func TestDatasetImportAsksThenSendsBatchesAndCommits(t *testing.T) {
	a, out, d := datasetHarness(t)
	os.WriteFile("tasks.csv", []byte("\xef\xbb\xbfid;title\n1;Write\n2;\"Two\nlines\"\n3;Ship\n"), 0o644)
	args := []string{"dataset", "import", "pilotage", "tasks", "tasks.csv", "--delimiter", ";"}
	if err := a.run(args); err == nil || !strings.Contains(err.Error(), "--yes") || len(d.begun) != 0 {
		t.Fatal("a script must pass --yes", err)
	}
	a.interactive = true
	a.in = strings.NewReader("n\n")
	if err := a.run(args); err == nil || len(d.begun) != 0 {
		t.Fatal("no imports nothing", err)
	}
	if !strings.Contains(out.String(), "replace the 12 row(s) of pilotage.tasks with 3 row(s) from tasks.csv") {
		t.Fatal(out.String())
	}
	a.in = strings.NewReader("y\n")
	if err := a.run(args); err != nil {
		t.Fatal(err)
	}
	if len(d.batches) != 1 || d.types[0] != "text/csv" || d.commits != 1 {
		t.Fatal(d.batches, d.types, d.commits)
	}
	if got := string(d.batches[0]); got != "id;title\n1;Write\n2;\"Two\nlines\"\n3;Ship\n" {
		t.Fatalf("%q", got)
	}
	request := d.begun[0]
	if request.Mode != "REPLACE" || request.Csv == nil || request.Csv.Delimiter != ";" || !strings.HasPrefix(request.IdempotencyKey, "cli-") {
		t.Fatal(request)
	}
	if !strings.Contains(out.String(), "committed, 3 received, 3 inserted") {
		t.Fatal(out.String())
	}
}

func TestDatasetImportRecognisesARerunAndReportsRejectedLines(t *testing.T) {
	a, out, d := datasetHarness(t)
	os.WriteFile("tasks.json", []byte(`[{"id":1},{"id":2}]`), 0o644)
	args := []string{"dataset", "import", "pilotage", "tasks", "tasks.json", "--yes"}
	if err := a.run(args); err != nil {
		t.Fatal(err)
	}
	key := d.begun[0].IdempotencyKey
	committed := func(id, key, at string) tenant.ImportStatus {
		return tenant.ImportStatus{ID: id, Table: "tasks", Status: "COMMITTED", IdempotencyKey: key, CommittedAt: &at, Received: 2, Inserted: 2}
	}

	// The table's last committed import is this file's: nothing is sent.
	d.begun, d.batches, d.commits = nil, nil, 0
	d.imports = []tenant.ImportStatus{committed("i1", key, "2026-12-01T10:00:00Z")}
	out.Reset()
	if err := a.run(args); err != nil || !strings.Contains(out.String(), "Nothing imported") ||
		!strings.Contains(out.String(), "(i1)") || len(d.begun) != 0 || len(d.batches) != 0 {
		t.Fatal(err, out.String(), d.begun)
	}

	// Another import replaced the table since: the file is loaded again, as a new import.
	d.imports = []tenant.ImportStatus{committed("i2", "other", "2026-12-02T10:00:00Z"), committed("i1", key, "2026-12-01T10:00:00Z")}
	out.Reset()
	if err := a.run(args); err != nil || strings.Contains(out.String(), "Nothing imported") ||
		len(d.begun) != 1 || d.begun[0].IdempotencyKey != key+"-1" || len(d.batches) != 1 || d.commits != 1 {
		t.Fatal(err, out.String(), d.begun)
	}

	d.imports, d.begun, d.batches, d.commits = nil, nil, nil, 0
	d.fail = map[int]tenant.RowError{0: {Line: 2, Column: "due", Reason: "not a date"}}
	err := a.run([]string{"dataset", "import", "pilotage", "tasks", "tasks.json", "--yes", "--mode", "upsert"})
	if err == nil || !strings.Contains(err.Error(), "nothing was changed") || d.commits != 0 {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "! row 2 (due): not a date") || d.types[0] != "application/json" || d.begun[0].Csv != nil {
		t.Fatal(out.String(), d.types)
	}
	var body struct{ Rows []map[string]any }
	if json.Unmarshal(d.batches[0], &body) != nil || len(body.Rows) != 2 {
		t.Fatal(string(d.batches[0]))
	}
}

// An import of the file that is over and was not committed (expired, failed, aborted) is never
// taken for the file's load: the rerun begins a new import and sends the rows.
func TestDatasetImportBeginsAgainAfterAnExpiredImport(t *testing.T) {
	a, out, d := datasetHarness(t)
	os.WriteFile("tasks.csv", []byte("id\n1\n2\n"), 0o644)
	args := []string{"dataset", "import", "pilotage", "tasks", "tasks.csv", "--yes"}
	if err := a.run(args); err != nil {
		t.Fatal(err)
	}
	key := d.begun[0].IdempotencyKey

	// The tenant lists the expired import: the next key is numbered.
	for _, status := range []string{"EXPIRED", "FAILED", "ABORTED"} {
		d.begun, d.batches, d.commits = nil, nil, 0
		d.imports = []tenant.ImportStatus{{ID: "old", Table: "tasks", Status: status, IdempotencyKey: key}}
		if err := a.run(args); err != nil {
			t.Fatal(status, err)
		}
		if len(d.begun) != 1 || d.begun[0].IdempotencyKey != key+"-1" || len(d.batches) != 1 || d.commits != 1 {
			t.Fatal(status, d.begun, len(d.batches), d.commits)
		}
	}

	// The tenant no longer lists it, and beginning with the key returns the expired import: a
	// second begin with a fresh key, and the rows are sent to that one.
	d.imports, d.begun, d.batches, d.commits = nil, nil, nil, 0
	d.status = "EXPIRED"
	out.Reset()
	if err := a.run(args); err != nil {
		t.Fatal(err)
	}
	if len(d.begun) != 2 || d.begun[0].IdempotencyKey != key || !strings.HasPrefix(d.begun[1].IdempotencyKey, key+"-") ||
		len(d.batches) != 1 || d.commits != 1 || !strings.Contains(out.String(), "committed, 3 received") {
		t.Fatal(d.begun, len(d.batches), d.commits, out.String())
	}
}

func TestCSVBatchesRepeatTheHeaderAndMapLinesBackToTheFile(t *testing.T) {
	var file strings.Builder
	file.WriteString("id,note\n")
	for i := 1; i <= 45_001; i++ {
		if i == 20_002 {
			file.WriteString(fmt.Sprintf("%d,\"a\nb\"\n", i))
			continue
		}
		file.WriteString(fmt.Sprintf("%d,x\n", i))
	}
	batches, err := csvBatches([]byte(file.String()), ',')
	if err != nil || len(batches) != 3 {
		t.Fatal(err, len(batches))
	}
	if batches[0].rows != 20_000 || batches[1].rows != 20_000 || batches[2].rows != 5_001 {
		t.Fatal(batches[0].rows, batches[1].rows, batches[2].rows)
	}
	second := string(batches[1].body)
	if !strings.HasPrefix(second, "id,note\n20001,x\n20002,\"a\nb\"\n20003,x\n") {
		t.Fatalf("%q", second[:60])
	}
	// Batch line 2 is row 20001 on file line 20002; the two-line record covers lines 20003 and
	// 20004, so the next row is on line 20005.
	if b := batches[1].starts; b[0] != 1 || b[1] != 20_002 || b[2] != 20_003 || b[3] != 20_004 || b[4] != 20_005 {
		t.Fatal(b[:5])
	}
	if _, err := csvBatches([]byte("a,b\n\"open,1\n"), ','); err == nil {
		t.Fatal("an unclosed quote is reported")
	}
}

func TestDatasetSQLSendsTypedParamsAndPrintsRows(t *testing.T) {
	a, out, d := datasetHarness(t)
	err := a.run([]string{"dataset", "sql", "SELECT * FROM tasks WHERE n > :n", "--param", "n=3", "--param", "s=abc", "--param", "zip=01234", "--param", `q="7"`, "--rows", "5"})
	if err != nil {
		t.Fatal(err)
	}
	if d.sql != "SELECT * FROM tasks WHERE n > :n" || d.rowLimit != 5 {
		t.Fatal(d.sql, d.rowLimit)
	}
	if d.params["n"] != 3.0 || d.params["s"] != "abc" || d.params["zip"] != "01234" || d.params["q"] != "7" {
		t.Fatal(d.params)
	}
	if out.String() != "x\tn\tz\na b\t3\t\n" {
		t.Fatalf("%q", out.String())
	}
	if err := a.run([]string{"dataset", "query", "pilotage"}); err == nil {
		t.Fatal("query needs DATASET and NAME")
	}
	if err := a.run([]string{"dataset", "query", "pilotage", "open_tasks"}); err != nil || d.sql != "pilotage.open_tasks" {
		t.Fatal(err, d.sql)
	}
}

func TestDatasetImportWaitsForABackgroundCommit(t *testing.T) {
	poll := feedPoll
	feedPoll = time.Millisecond
	defer func() { feedPoll = poll }()
	a, out, d := datasetHarness(t)
	os.WriteFile("tasks.csv", []byte("id\n1\n2\n3\n"), 0o644)
	d.background = 3
	if err := a.run([]string{"dataset", "import", "pilotage", "tasks", "tasks.csv", "--yes"}); err != nil {
		t.Fatal(err)
	}
	if d.commits != 1 || d.polls != 3 || !strings.Contains(out.String(), "committed, 3 received, 3 inserted") {
		t.Fatal(d.commits, d.polls, out.String())
	}

	// The worker could not commit it: the error is reported, and running the same import again
	// commits it again without resending its rows.
	d.polls, d.commitError = 0, "The table changed while this import was being merged; commit it again"
	err := a.run([]string{"dataset", "import", "pilotage", "tasks", "tasks.csv", "--yes"})
	if err == nil || !strings.Contains(err.Error(), "could not be committed: The table changed") {
		t.Fatal(err)
	}
	d.status, d.begun, d.batches, d.background, d.commitError = "COMMITTING", nil, nil, 0, ""
	if err := a.run([]string{"dataset", "import", "pilotage", "tasks", "tasks.csv", "--yes"}); err != nil {
		t.Fatal(err)
	}
	if len(d.batches) != 0 || d.commits != 3 {
		t.Fatal(len(d.batches), d.commits)
	}
}
