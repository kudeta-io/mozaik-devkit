package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

const clientsCSV = "\xef\xbb\xbfclient_key,name\n1,Alpha\n2,Beta\n"

// seedProject is a project whose package declares dataset base.gold (named gold) with tables
// clients and months, and whose data folder ../data/gold sits outside the package.
func seedProject(t *testing.T, a app, seed any) string {
	t.Helper()
	project := filepath.Join(t.TempDir(), "example")
	if err := a.run([]string{"init", project}); err != nil {
		t.Fatal(err)
	}
	in(t, project)
	module := filepath.Join(project, "configurations/default/modules/base")
	manifest, _ := os.ReadFile(filepath.Join(module, "manifest.json"))
	doc, _ := ojson.ParseObject(manifest)
	doc.Object("definitions").Set("datasets", "src/datasets")
	writeJSON(filepath.Join(module, "manifest.json"), doc)
	table := func(name string) any {
		return map[string]any{"name": name, "key": []string{"client_key"}, "columns": []any{
			map[string]any{"name": "client_key", "type": "INT"}, map[string]any{"name": "name", "type": "STRING"}}}
	}
	writeJSON(filepath.Join(module, "src/datasets/gold.json"), map[string]any{
		"key": "base.gold", "name": "gold", "tables": []any{table("clients"), table("months")}})
	data := filepath.Join(project, "data/gold")
	os.MkdirAll(data, 0o755)
	os.WriteFile(filepath.Join(data, "clients.csv"), []byte(clientsCSV), 0o644)
	os.WriteFile(filepath.Join(data, "months.csv"), []byte("client_key,name\n1,Jan\n"), 0o644)
	p, err := a.loadProject("")
	if err != nil {
		t.Fatal(err)
	}
	p.config.Set("seed", seed)
	p.rememberTenant("https://api.example.test/api/v1", "349b6781-b78e-4a89-8dd3-8876a7b0ed24", "")
	return project
}

func goldSeed(mode string) any {
	return map[string]any{"datasets": map[string]any{"gold": map[string]any{"from": "data/gold", "mode": mode}}}
}

func TestValidateChecksTheSeedAndNamesTheField(t *testing.T) {
	a, out, _, _ := harness(t)
	project := seedProject(t, a, goldSeed("replace"))
	if err := a.run([]string{"validate", "--local"}); err != nil {
		t.Fatal("a seed whose files are there is valid", err, out.String())
	}
	sum := sha256.Sum256([]byte(clientsCSV))
	writeJSON(filepath.Join(project, "data/gold/manifest.json"), map[string]any{"dataset": "gold", "tables": map[string]any{
		"clients": map[string]any{"sha256": hex.EncodeToString(sum[:])},
		"months":  map[string]any{"sha256": strings.Repeat("0", 64)},
	}})
	out.Reset()
	if err := a.run([]string{"validate", "--local"}); err == nil ||
		!strings.Contains(out.String(), "/configurations/default/seed/datasets/gold/from table months: data/gold/months.csv does not match the sha256") ||
		strings.Contains(out.String(), "table clients") {
		t.Fatal("a file that differs from its manifest is an error", err, out.String())
	}

	cases := map[string]struct {
		seed any
		want string
	}{
		"folder": {goldSeed("replace"), ""},
		"missing": {map[string]any{"datasets": map[string]any{"gold": map[string]any{"from": "data/none"}}},
			"/configurations/default/seed/datasets/gold/from from data/none: no such folder"},
		"absolute": {map[string]any{"datasets": map[string]any{"gold": map[string]any{"from": "/tmp"}}},
			"/configurations/default/seed/datasets/gold/from from /tmp is absolute"},
		"mode": {goldSeed("upsert"), "/configurations/default/seed/datasets/gold/mode mode must be replace or once"},
		"undeclared": {map[string]any{"datasets": map[string]any{"silver": map[string]any{"from": "data/gold"}}},
			"/configurations/default/seed/datasets/silver the package declares no dataset silver (it declares gold)"},
		"field": {map[string]any{"records": map[string]any{}}, "/configurations/default/seed/records unknown seed field records"},
	}
	os.Remove(filepath.Join(project, "data/gold/manifest.json"))
	for name, c := range cases {
		p, _ := a.loadProject("")
		p.config.Set("seed", c.seed)
		p.save()
		out.Reset()
		err := a.run([]string{"validate", "--local"})
		if c.want == "" {
			if err != nil {
				t.Fatal(name, err, out.String())
			}
			continue
		}
		if err == nil || !strings.Contains(out.String(), "error: mozaik.json "+c.want) {
			t.Fatal(name, err, out.String())
		}
	}

	// A table the dataset does not declare, by its definition key.
	os.WriteFile(filepath.Join(project, "data/gold/extra.csv"), []byte("a\n1\n"), 0o644)
	p, _ := a.loadProject("")
	p.config.Set("seed", map[string]any{"datasets": map[string]any{"base.gold": map[string]any{"from": "data/gold"}}})
	p.save()
	out.Reset()
	if err := a.run([]string{"validate", "--local"}); err == nil ||
		!strings.Contains(out.String(), "table extra is not a table of dataset gold (it has clients, months)") {
		t.Fatal(err, out.String())
	}
}

// seedTenant answers dataset calls as a tenant whose tables clients and months hold rows, and
// remembers the imports it committed.
type seedTenant struct {
	*datasetTenant
	rows      map[string]int64
	committed []tenant.ImportStatus
	table     string
}

func (s *seedTenant) DatasetTable(dataset, table string) (tenant.TableInfo, error) {
	return tenant.TableInfo{Dataset: dataset, Name: table, RowCount: s.rows[table], Status: "READY"}, nil
}
func (s *seedTenant) Imports(dataset, table string, _ int) ([]tenant.ImportStatus, error) {
	var out []tenant.ImportStatus
	for _, i := range s.committed {
		if i.Table == table {
			out = append(out, i)
		}
	}
	return out, nil
}
func (s *seedTenant) ImportBegin(dataset, table string, request tenant.ImportRequest) (tenant.ImportStatus, error) {
	s.table = table
	s.begun = append(s.begun, request)
	return tenant.ImportStatus{ID: "imp-" + table, Status: "OPEN", Dataset: dataset, Table: table}, nil
}
func (s *seedTenant) ImportCommit(string) (tenant.ImportStatus, error) {
	at := s.now()
	done := tenant.ImportStatus{ID: "imp-" + s.table, Dataset: "gold", Table: s.table, Status: "COMMITTED",
		Inserted: 2, Deleted: s.rows[s.table], IdempotencyKey: s.begun[len(s.begun)-1].IdempotencyKey, CommittedAt: &at}
	s.committed = append(s.committed, done)
	s.rows[s.table] = 2
	return done, nil
}

// now is a commit time later than every earlier one.
func (s *seedTenant) now() string {
	return fmt.Sprintf("2026-12-09T14:%02d:00.5Z", len(s.committed))
}

func seedHarness(t *testing.T, mode string) (app, *strings.Builder, *seedTenant) {
	a, _, _, r := harness(t)
	s := &seedTenant{datasetTenant: &datasetTenant{recorder: r}, rows: map[string]int64{"clients": 0, "months": 7}}
	a.tenant = func(string, string) tenant.Activator { return s }
	seedProject(t, a, goldSeed(mode))
	var b strings.Builder
	a.out = &b
	return a, &b, s
}

func TestSeedLoadsChangedTablesOnceAndThenSendsNothing(t *testing.T) {
	a, out, s := seedHarness(t, "replace")
	if err := a.run([]string{"seed", "v2", "--dry-run"}); err != nil || len(s.begun) != 0 ||
		!strings.Contains(out.String(), "dataset gold (replace, from data/gold):") ||
		!strings.Contains(out.String(), "+ clients: would load 2 rows") ||
		!strings.Contains(out.String(), "~ months: would replace 7 rows with 1") {
		t.Fatal("a dry run reports the plan per table and sends nothing", err, out.String())
	}

	out.Reset()
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil || len(s.begun) != 2 || len(s.batches) != 2 {
		t.Fatal(err, out.String(), s.begun)
	}
	if !strings.Contains(out.String(), "clients: loaded, 2 inserted, 0 deleted") ||
		!strings.Contains(out.String(), "months: replaced, 2 inserted, 7 deleted") {
		t.Fatal(out.String())
	}
	if !strings.HasPrefix(string(s.batches[0]), "client_key,name\n1,Alpha") {
		t.Fatalf("the file is sent without its byte order mark: %q", s.batches[0])
	}
	key := s.begun[0].IdempotencyKey
	if !strings.HasPrefix(key, "seed-") || len(key) != 45 || s.begun[0].Mode != "REPLACE" {
		t.Fatal("the key is derived from the file", s.begun[0])
	}

	out.Reset()
	if err := a.run([]string{"seed", "v2", "--dry-run", "--json"}); err != nil || len(s.begun) != 2 {
		t.Fatal("a second run finds both tables unchanged and sends nothing", err, out.String())
	}
	var result struct {
		Created  []any `json:"created"`
		Datasets []struct {
			Dataset string                           `json:"dataset"`
			Tables  []struct{ Table, Action string } `json:"tables"`
		} `json:"datasets"`
	}
	if err := json.Unmarshal([]byte(out.String()), &result); err != nil || len(result.Created) != 2 ||
		len(result.Datasets) != 1 || result.Datasets[0].Tables[0].Action != "unchanged" || result.Datasets[0].Tables[1].Action != "unchanged" {
		t.Fatal("--json reports the organization and the datasets", err, out.String())
	}

	// Another import replaced months: the seed loads its file again, under a new key.
	at := s.now()
	s.committed = append(s.committed, tenant.ImportStatus{Table: "months", Status: "COMMITTED", IdempotencyKey: "cli-x", CommittedAt: &at})
	out.Reset()
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil || len(s.begun) != 3 ||
		s.begun[2].IdempotencyKey != s.begun[1].IdempotencyKey+"-1" {
		t.Fatal(err, out.String(), s.begun)
	}

	// A changed file makes another key.
	os.WriteFile("data/gold/clients.csv", []byte("client_key,name\n1,Alpha\n"), 0o644)
	out.Reset()
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil || len(s.begun) != 4 || s.begun[3].IdempotencyKey == key {
		t.Fatal(err, out.String(), s.begun)
	}
}

func TestSeedOnceFillsOnlyEmptyTables(t *testing.T) {
	a, out, s := seedHarness(t, "once")
	if err := a.run([]string{"seed", "v2", "--yes"}); err != nil || len(s.begun) != 1 || s.table != "clients" ||
		!strings.Contains(out.String(), "- months: skipped, the table is not empty (7 rows; mode once)") {
		t.Fatal(err, out.String(), s.begun)
	}
	out.Reset()
	if err := a.run([]string{"seed", "v2", "--dry-run"}); err != nil ||
		!strings.Contains(out.String(), "= clients: unchanged (2 rows)") {
		t.Fatal(err, out.String())
	}
}

func TestSeedRefusesABrokenSeedBeforeSendingAnything(t *testing.T) {
	a, out, s := seedHarness(t, "replace")
	os.Remove("data/gold/months.csv")
	os.WriteFile("data/gold/other.csv", []byte("a\n1\n"), 0o644)
	if err := a.run([]string{"seed", "v2", "--yes"}); err == nil || len(s.seeded) != 0 || len(s.begun) != 0 ||
		!strings.Contains(out.String(), "table other is not a table of dataset gold") {
		t.Fatal(err, out.String())
	}
}
