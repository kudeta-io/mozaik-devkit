package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/check"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

// Seed datasets: a configuration in mozaik.json may name folders of rows to load into the
// tenant's datasets, as "seed": {"datasets": {"<dataset>": {"from": "<folder>", "mode": "replace"}}}.
// The rows are not part of the package: mozaik seed sends them through the tenant's dataset
// import API, and a data change makes no configuration version.
//
// Seeding keeps no state on the machine that runs it. Every import begins with an idempotency
// key derived from the table's file (loadKey), and the tenant reports, per table, the key of the
// import that last committed: when it is this file's, the table is unchanged.

// Seed modes: replace loads a table again when its file changed (or another import replaced it);
// once loads only into an empty table and never overwrites the tenant's rows.
const (
	seedReplace = "replace"
	seedOnce    = "once"
)

// seedDataset is one entry of a configuration's seed.datasets.
type seedDataset struct {
	name, from, mode string
	// field is the entry's JSON pointer in mozaik.json, for messages.
	field string
	dir   string
}

// seedTable is one table's file, checked and split into batches.
type seedTable struct {
	name, file string
	rows       int
	batches    []batch
	// digest is the file's sha256; key the idempotency key of loading it (loadKey).
	digest, key string
}

// seedPlan is what seeding does to one table; Import is the import that did it.
type seedPlan struct {
	Table string `json:"table"`
	// Action is load (an empty table), replace, unchanged or skip (mode once, the table is not empty).
	Action     string               `json:"action"`
	Rows       int                  `json:"rows"`
	TenantRows int64                `json:"tenantRows"`
	Import     *tenant.ImportStatus `json:"import,omitempty"`
	seed       seedTable
	// next is the idempotency key the import begins with: an open one of this file to resume,
	// or the file's key, numbered once it was used for an import that is over.
	next string
}

type seedDatasetPlan struct {
	Dataset string      `json:"dataset"`
	From    string      `json:"from"`
	Mode    string      `json:"mode"`
	Tables  []*seedPlan `json:"tables"`
}

// changes counts the tables seeding would load or replace.
func changes(plans []seedDatasetPlan) int {
	n := 0
	for _, d := range plans {
		for _, t := range d.Tables {
			if t.Action == "load" || t.Action == "replace" {
				n++
			}
		}
	}
	return n
}

func seedIssue(field, message string) check.Issue {
	return check.Issue{File: "mozaik.json", Path: field, Message: message}
}

// seedDatasets reads the configuration's seed block; issues name the field that is wrong.
func (p *project) seedDatasets() ([]seedDataset, []check.Issue) {
	base := "/configurations/" + p.name + "/seed"
	if _, present := p.config.Get("seed"); !present {
		return nil, nil
	}
	block := p.config.Object("seed")
	if block == nil {
		return nil, []check.Issue{seedIssue(base, "seed must be an object, e.g. {\"datasets\": {...}}")}
	}
	var issues []check.Issue
	for _, key := range block.Keys {
		if key != "datasets" && key != "documents" {
			issues = append(issues, seedIssue(base+"/"+key, "unknown seed field "+key+"; seed takes datasets and documents"))
		}
	}
	if _, has := block.Get("datasets"); !has {
		return nil, issues
	}
	datasets := block.Object("datasets")
	if datasets == nil {
		return nil, append(issues, seedIssue(base+"/datasets", "datasets must be an object naming each dataset"))
	}
	// Relative to the project folder as it is on disk, however it was reached (a symbolic link).
	root := p.root
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	var out []seedDataset
	for _, name := range datasets.Keys {
		field := base + "/datasets/" + name
		entry := datasets.Object(name)
		if entry == nil {
			issues = append(issues, seedIssue(field, "must be an object: {\"from\": \"<folder>\", \"mode\": \"replace\"}"))
			continue
		}
		for _, key := range entry.Keys {
			if key != "from" && key != "mode" {
				issues = append(issues, seedIssue(field+"/"+key, "unknown field "+key+"; a seeded dataset takes from and mode"))
			}
		}
		d := seedDataset{name: name, from: entry.String("from"), mode: entry.String("mode"), field: field}
		if v, _ := entry.Get("mode"); v == nil {
			d.mode = seedReplace
		} else if d.mode != seedReplace && d.mode != seedOnce {
			issues = append(issues, seedIssue(field+"/mode", fmt.Sprintf("mode must be replace or once, not %v", v)))
			continue
		}
		local := d.from
		switch {
		case strings.TrimSpace(local) == "":
			issues = append(issues, seedIssue(field+"/from", "from must name the folder of the dataset's files, relative to the project"))
			continue
		case filepath.IsAbs(local) || strings.HasPrefix(local, "/") || strings.HasPrefix(local, `\`) || filepath.VolumeName(local) != "":
			issues = append(issues, seedIssue(field+"/from", "from "+local+" is absolute; give it relative to the project folder"))
			continue
		}
		d.dir = filepath.Join(root, filepath.FromSlash(local))
		if info, err := os.Stat(d.dir); err != nil || !info.IsDir() {
			issues = append(issues, seedIssue(field+"/from", "from "+local+": no such folder ("+d.dir+")"))
			continue
		}
		out = append(out, d)
	}
	return out, issues
}

// tables reads a dataset folder. With a manifest.json, its "tables" name each table with the
// sha256 of its file (<table>.csv unless it says "file"), and every file must match; without
// one, each .csv file is a table named after the file.
func (d seedDataset) tables() ([]seedTable, []check.Issue) {
	field := d.field + "/from"
	manifestFile := filepath.Join(d.dir, "manifest.json")
	type entry struct{ name, file, sha string }
	var entries []entry
	var issues []check.Issue
	if data, err := os.ReadFile(manifestFile); err == nil {
		var manifest struct {
			Dataset *string                    `json:"dataset"`
			Tables  map[string]json.RawMessage `json:"tables"`
		}
		if err := json.Unmarshal(data, &manifest); err != nil || manifest.Tables == nil {
			return nil, []check.Issue{seedIssue(field, d.from+"/manifest.json must be a JSON object whose \"tables\" give each table's sha256")}
		}
		if manifest.Dataset != nil && *manifest.Dataset != d.name {
			issues = append(issues, seedIssue(field, fmt.Sprintf("%s/manifest.json is the data of dataset %q, not %q", d.from, *manifest.Dataset, d.name)))
		}
		for name, raw := range manifest.Tables {
			var t struct{ File, Sha256 string }
			json.Unmarshal(raw, &t)
			if t.File == "" {
				t.File = name + ".csv"
			}
			if t.Sha256 == "" {
				issues = append(issues, seedIssue(field, d.from+"/manifest.json: table "+name+" gives no sha256"))
				continue
			}
			entries = append(entries, entry{name, t.File, strings.ToLower(t.Sha256)})
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, []check.Issue{seedIssue(field, err.Error())}
	} else {
		files, _ := filepath.Glob(filepath.Join(d.dir, "*.csv"))
		for _, f := range files {
			entries = append(entries, entry{name: strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)), file: filepath.Base(f)})
		}
	}
	if len(entries) == 0 && len(issues) == 0 {
		return nil, []check.Issue{seedIssue(field, d.from+" holds no table: put a <table>.csv file per table there, or a manifest.json naming them")}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].name < entries[j].name })
	var out []seedTable
	for _, e := range entries {
		if strings.Contains(e.file, "..") || filepath.IsAbs(e.file) {
			issues = append(issues, seedIssue(field, d.from+"/manifest.json: table "+e.name+" names a file outside the folder: "+e.file))
			continue
		}
		data, err := os.ReadFile(filepath.Join(d.dir, filepath.FromSlash(e.file)))
		if err != nil {
			issues = append(issues, seedIssue(field, fmt.Sprintf("table %s: %s/%s is missing", e.name, d.from, e.file)))
			continue
		}
		sum := sha256.Sum256(data)
		if e.sha != "" && hex.EncodeToString(sum[:]) != e.sha {
			issues = append(issues, seedIssue(field, fmt.Sprintf("table %s: %s/%s does not match the sha256 in manifest.json; regenerate the data or the manifest", e.name, d.from, e.file)))
			continue
		}
		batches, err := csvBatches(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), ',')
		if err != nil {
			issues = append(issues, seedIssue(field, fmt.Sprintf("table %s: %s/%s: %v", e.name, d.from, e.file, err)))
			continue
		}
		t := seedTable{name: e.name, file: e.file, batches: batches, digest: hex.EncodeToString(sum[:])}
		for _, b := range batches {
			t.rows += b.rows
		}
		out = append(out, t)
	}
	return out, issues
}

// loadKey is the idempotency key of loading a file (its sha256) into a table: the same file
// makes the same key.
func loadKey(dataset, table, digest string) string {
	sum := sha256.Sum256([]byte(dataset + "\x00" + table + "\x00" + digest))
	return "seed-" + hex.EncodeToString(sum[:])[:40]
}

// ofKey tells whether an import began with a file's key, numbered or not.
func ofKey(used, key string) bool {
	return used == key || strings.HasPrefix(used, key+"-")
}

// importHistory reads a table's imports (as the tenant lists them) for a file whose imports begin
// with key. last is the table's last committed import, whoever made it: the table holds the file
// only when that one began with the file's key. next is the key to begin with: an import of the
// file still OPEN or COMMITTING, to resume it, else the file's key, numbered once an import that
// is over (committed, failed, aborted or expired) used it.
func importHistory(imports []tenant.ImportStatus, table, key string) (last *tenant.ImportStatus, next string) {
	var lastAt time.Time
	used := map[string]bool{}
	for i, imp := range imports {
		if imp.Table != "" && imp.Table != table {
			continue
		}
		used[imp.IdempotencyKey] = true
		if (imp.Status == "OPEN" || imp.Status == "COMMITTING") && ofKey(imp.IdempotencyKey, key) && next == "" {
			next = imp.IdempotencyKey
		}
		if imp.Status == "COMMITTED" && imp.CommittedAt != nil {
			at, err := time.Parse(time.RFC3339Nano, *imp.CommittedAt)
			if err == nil && (last == nil || at.After(lastAt)) {
				last, lastAt = &imports[i], at
			}
		}
	}
	for n := 1; next == ""; n++ {
		if numbered := key + "-" + strconv.Itoa(n); !used[key] {
			next = key
		} else if !used[numbered] {
			next = numbered
		}
	}
	return last, next
}

// resumable tells whether a begun import still takes batches or a commit. Any other status is an
// import that is over: its key was used before (by an import older than the tenant lists).
func resumable(s tenant.ImportStatus) bool {
	return s.Status == "OPEN" || s.Status == "COMMITTING"
}

// declaredDataset resolves a seeded dataset against the package: by the name the tenant knows it by,
// or by its definition key. It returns the name.
func declaredDataset(d seedDataset, tables []seedTable, datasets []check.Dataset) (string, []check.Issue) {
	for _, candidate := range datasets {
		if d.name != candidate.Name && d.name != candidate.Key {
			continue
		}
		known := map[string]bool{}
		for _, t := range candidate.Tables {
			known[t] = true
		}
		var issues []check.Issue
		for _, t := range tables {
			if !known[t.name] {
				issues = append(issues, seedIssue(d.field+"/from", fmt.Sprintf("table %s is not a table of dataset %s (it has %s)", t.name, candidate.Name, strings.Join(candidate.Tables, ", "))))
			}
		}
		return candidate.Name, issues
	}
	var names []string
	for _, c := range datasets {
		names = append(names, c.Name)
	}
	known := "it declares none"
	if len(names) > 0 {
		known = "it declares " + strings.Join(names, ", ")
	}
	return "", []check.Issue{seedIssue(d.field, "the package declares no dataset "+d.name+" ("+known+")")}
}

// seedCheck reads every seeded dataset and checks it against the package's datasets. The
// datasets it returns are named as the tenant knows them.
func (p *project) seedCheck(datasets []check.Dataset) ([]seedDataset, map[string][]seedTable, []check.Issue) {
	list, issues := p.seedDatasets()
	tables := map[string][]seedTable{}
	var out []seedDataset
	for _, d := range list {
		t, found := d.tables()
		issues = append(issues, found...)
		name, found := declaredDataset(d, t, datasets)
		issues = append(issues, found...)
		if name == "" {
			continue
		}
		d.name = name
		for i := range t {
			t[i].key = loadKey(name, t[i].name, t[i].digest)
		}
		out = append(out, d)
		tables[name] = t
	}
	return out, tables, issues
}

// planSeed says what seeding each table would do, from what the tenant reports.
func planSeed(client tenant.Datasets, d seedDataset, tables []seedTable) (seedDatasetPlan, error) {
	plan := seedDatasetPlan{Dataset: d.name, From: d.from, Mode: d.mode}
	for _, t := range tables {
		info, err := client.DatasetTable(d.name, t.name)
		if err != nil {
			return plan, fmt.Errorf("dataset %s, table %s: %w (the active configuration must declare it: push and activate the package first)", d.name, t.name, err)
		}
		imports, err := client.Imports(d.name, t.name, 100)
		if err != nil {
			return plan, err
		}
		p := &seedPlan{Table: t.name, Rows: t.rows, TenantRows: info.RowCount, seed: t}
		var latest *tenant.ImportStatus
		latest, p.next = importHistory(imports, t.name, t.key)
		switch {
		case latest != nil && ofKey(latest.IdempotencyKey, t.key) && info.Status == "READY":
			p.Action = "unchanged"
		case d.mode == seedOnce && info.RowCount > 0:
			p.Action = "skip"
		case info.RowCount == 0:
			p.Action = "load"
		default:
			p.Action = "replace"
		}
		plan.Tables = append(plan.Tables, p)
	}
	return plan, nil
}

// applySeed loads one table as planned.
func (a app) applySeed(client tenant.Datasets, dataset string, p *seedPlan, quiet bool) error {
	request := tenant.ImportRequest{Mode: "REPLACE", IdempotencyKey: p.next,
		Csv: &tenant.CsvFormat{Delimiter: ",", Header: true, NullToken: ""}}
	started, err := client.ImportBegin(dataset, p.Table, request)
	if err != nil {
		return err
	}
	if !resumable(started) {
		// The key was used by an import older than the tenant lists: begin a new one.
		request.IdempotencyKey = p.seed.key + "-" + strconv.FormatInt(time.Now().UnixMilli(), 36)
		if started, err = client.ImportBegin(dataset, p.Table, request); err != nil {
			return err
		}
	}
	done, err := a.sendAndCommit(client, started, p.seed.batches, false, quiet)
	if err != nil {
		return fmt.Errorf("dataset %s, table %s: %w", dataset, p.Table, err)
	}
	p.Import = &done
	if done.CommitError != nil {
		return fmt.Errorf("dataset %s, table %s: the import could not be committed: %s; run mozaik seed again to retry", dataset, p.Table, *done.CommitError)
	}
	if done.Status != "COMMITTED" {
		return fmt.Errorf("dataset %s, table %s: the import is %s", dataset, p.Table, strings.ToLower(done.Status))
	}
	return nil
}

// printSeedDatasets writes the plan, or what was done, one line per table.
func (a app) printSeedDatasets(plans []seedDatasetPlan, applied bool) {
	for _, d := range plans {
		fmt.Fprintf(a.out, "dataset %s (%s, from %s):\n", d.Dataset, d.Mode, d.From)
		for _, t := range d.Tables {
			switch {
			case t.Import != nil:
				fmt.Fprintf(a.out, "  %s: %sed, %d inserted, %d deleted\n", t.Table, strings.TrimSuffix(t.Action, "e"), t.Import.Inserted, t.Import.Deleted)
			case t.Action == "unchanged":
				fmt.Fprintf(a.out, "  = %s: unchanged (%d rows)\n", t.Table, t.TenantRows)
			case t.Action == "skip":
				fmt.Fprintf(a.out, "  - %s: skipped, the table is not empty (%d rows; mode once)\n", t.Table, t.TenantRows)
			case t.Action == "load" && !applied:
				fmt.Fprintf(a.out, "  + %s: would load %d rows\n", t.Table, t.Rows)
			case t.Action == "replace" && !applied:
				fmt.Fprintf(a.out, "  ~ %s: would replace %d rows with %d\n", t.Table, t.TenantRows, t.Rows)
			}
		}
	}
}
