package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/check"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

// Seed documents: a configuration in mozaik.json may name folders of documents to create in the
// tenant, as "seed": {"documents": {"<set>": {"from": "<folder>", "mode": "replace"}}}. Like
// seeded datasets, the documents are not part of the package: mozaik seed sends them through
// the tenant's document import API. mozaik documents import sends any such folder, for a
// migration.
//
// A folder holds documents.jsonl, one document per line, the files it names, and optionally
// dossiers.json, the dossiers the documents are filed in (created when the tenant has no dossier
// with that key). A line is a document import item as the API takes it, except that each
// version names its "file" (relative to the folder) instead of its checksum and size; a
// document of one version may say "file" itself, and "dossierKeys" is short for
// relations.dossierKeys.
//
// Seeding keeps no state on the machine: an import begins with a key derived from the set's
// name and content, and the tenant lists its imports by key. When the import of this content is
// committed, the set is unchanged.

const (
	documentsFile = "documents.jsonl"
	dossiersFile  = "dossiers.json"
	// documentsBatch items are declared per call (the tenant takes at most 500).
	documentsBatch = 200
	// documentsUploads files are sent at once.
	documentsUploads = 8
)

// Stage modes a set may give its documents that say none themselves.
var stageModes = map[string]bool{"none": true, "fill-gaps": true, "full": true}

// documentSet is one entry of a configuration's seed.documents, or the folder of mozaik
// documents import.
type documentSet struct {
	name, from, mode, stages string
	field, dir               string
}

// documentVersion is a version's file, read and checked.
type documentVersion struct {
	file   string
	path   string
	sha256 string
	size   int64
}

// documentItem is one line: the item as the API takes it, and its versions' files.
type documentItem struct {
	externalID string
	item       map[string]any
	versions   []documentVersion
	line       int
}

// loadedSet is a set's folder, read and checked.
type loadedSet struct {
	items    []documentItem
	dossiers []map[string]any
	digest   string
}

var itemFields = map[string]bool{"externalId": true, "file": true, "versions": true, "name": true, "mimeType": true,
	"folderId": true, "documentTypeKey": true, "metadata": true, "taxonomyKeys": true, "dossierKeys": true,
	"original": true, "history": true, "entities": true, "relations": true, "access": true, "stages": true}

var versionFields = map[string]bool{"file": true, "mimeType": true, "name": true, "original": true, "text": true}

// seedDocumentSets reads the configuration's seed.documents; issues name the field that is wrong.
func (p *project) seedDocumentSets() ([]documentSet, []check.Issue) {
	base := "/configurations/" + p.name + "/seed/documents"
	block := p.config.Object("seed")
	if block == nil {
		return nil, nil
	}
	if _, has := block.Get("documents"); !has {
		return nil, nil
	}
	sets := block.Object("documents")
	if sets == nil {
		return nil, []check.Issue{seedIssue(base, "documents must be an object naming each document set")}
	}
	root := p.root
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	var out []documentSet
	var issues []check.Issue
	for _, name := range sets.Keys {
		field := base + "/" + name
		entry := sets.Object(name)
		if entry == nil {
			issues = append(issues, seedIssue(field, "must be an object: {\"from\": \"<folder>\", \"mode\": \"replace\"}"))
			continue
		}
		if !keyPattern(name) {
			issues = append(issues, seedIssue(field, "a document set's name takes letters, digits, '.', '_' and '-'"))
			continue
		}
		for _, key := range entry.Keys {
			if key != "from" && key != "mode" && key != "stages" {
				issues = append(issues, seedIssue(field+"/"+key, "unknown field "+key+"; a document set takes from, mode and stages"))
			}
		}
		d := documentSet{name: name, from: entry.String("from"), mode: entry.String("mode"), stages: entry.String("stages"), field: field}
		if v, _ := entry.Get("mode"); v == nil {
			d.mode = seedReplace
		} else if d.mode != seedReplace && d.mode != seedOnce {
			issues = append(issues, seedIssue(field+"/mode", fmt.Sprintf("mode must be replace or once, not %v", v)))
			continue
		}
		if v, _ := entry.Get("stages"); v == nil {
			d.stages = "fill-gaps"
		} else if !stageModes[d.stages] {
			issues = append(issues, seedIssue(field+"/stages", fmt.Sprintf("stages must be none, fill-gaps or full, not %v", v)))
			continue
		}
		switch local := d.from; {
		case strings.TrimSpace(local) == "":
			issues = append(issues, seedIssue(field+"/from", "from must name the folder of the documents, relative to the project"))
			continue
		case filepath.IsAbs(local) || strings.HasPrefix(local, "/") || strings.HasPrefix(local, `\`) || filepath.VolumeName(local) != "":
			issues = append(issues, seedIssue(field+"/from", "from "+local+" is absolute; give it relative to the project folder"))
			continue
		}
		d.dir = filepath.Join(root, filepath.FromSlash(d.from))
		if info, err := os.Stat(d.dir); err != nil || !info.IsDir() {
			issues = append(issues, seedIssue(field+"/from", "from "+d.from+": no such folder ("+d.dir+")"))
			continue
		}
		out = append(out, d)
	}
	return out, issues
}

func keyPattern(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for i, c := range s {
		ok := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || i > 0 && (c == '.' || c == '_' || c == '-')
		if !ok {
			return false
		}
	}
	return true
}

// load reads and checks the set's folder; idPrefix goes before every external id (a seeded set's
// name, so two sets never share a document).
func (d documentSet) load(idPrefix string, known *check.Report) (loadedSet, []check.Issue) {
	field := d.field
	var issues []check.Issue
	add := func(where, message string) { issues = append(issues, seedIssue(field, where+": "+message)) }
	data, err := os.ReadFile(filepath.Join(d.dir, documentsFile))
	if err != nil {
		return loadedSet{}, []check.Issue{seedIssue(field, d.from+" holds no "+documentsFile+": put one document per line there")}
	}
	var set loadedSet
	hash := sha256.New()
	fmt.Fprintf(hash, "stages=%s\x00", d.stages)
	hash.Write(data)
	if raw, err := os.ReadFile(filepath.Join(d.dir, dossiersFile)); err == nil {
		hash.Write([]byte("\x00dossiers\x00"))
		hash.Write(raw)
		if err := json.Unmarshal(raw, &set.dossiers); err != nil {
			add(d.from+"/"+dossiersFile, "must be a JSON array of dossiers ({\"key\", \"title\", \"dossierTypeKey\", \"access\"})")
		}
		for i, dossier := range set.dossiers {
			key, _ := dossier["key"].(string)
			title, _ := dossier["title"].(string)
			if key == "" || title == "" {
				add(fmt.Sprintf("%s/%s[%d]", d.from, dossiersFile, i), "a dossier needs a key and a title")
			}
			if t, ok := dossier["dossierTypeKey"].(string); ok && known != nil && known.DossierTypes != nil && !known.DossierTypes[t] {
				add(fmt.Sprintf("%s/%s[%d]", d.from, dossiersFile, i), "the package declares no dossier type "+t)
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return loadedSet{}, []check.Issue{seedIssue(field, err.Error())}
	}
	ids := map[string]int{}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 1<<20), 16<<20)
	for n := 1; scanner.Scan(); n++ {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		at := fmt.Sprintf("%s/%s line %d", d.from, documentsFile, n)
		var raw map[string]any
		if err := json.Unmarshal(line, &raw); err != nil {
			add(at, "not a JSON object: "+err.Error())
			continue
		}
		item, problems := d.item(raw, idPrefix, known)
		for _, p := range problems {
			add(at, p)
		}
		if len(problems) > 0 {
			continue
		}
		item.line = n
		if first, seen := ids[item.externalID]; seen {
			add(at, fmt.Sprintf("externalId %s is also on line %d", item.externalID, first))
			continue
		}
		ids[item.externalID] = n
		for _, v := range item.versions {
			fmt.Fprintf(hash, "\x00%s\x00%s", v.file, v.sha256)
		}
		set.items = append(set.items, item)
	}
	if err := scanner.Err(); err != nil {
		add(d.from+"/"+documentsFile, err.Error())
	}
	if len(set.items) == 0 && len(issues) == 0 {
		add(d.from+"/"+documentsFile, "holds no document")
	}
	set.digest = hex.EncodeToString(hash.Sum(nil))
	return set, issues
}

// item turns a line into the API's item: checksums, sizes and media types of its files, the
// set's stage mode when it gives none, relations.dossierKeys from dossierKeys.
func (d documentSet) item(raw map[string]any, idPrefix string, known *check.Report) (documentItem, []string) {
	var problems []string
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !itemFields[k] {
			problems = append(problems, "unknown field "+k)
		}
	}
	problems = append(problems, itemShapeProblems(raw)...)
	var versions []map[string]any
	if file, ok := raw["file"].(string); ok {
		if _, both := raw["versions"]; both {
			problems = append(problems, "give either file or versions")
		}
		versions = []map[string]any{{"file": file}}
		if m, ok := raw["mimeType"].(string); ok {
			versions[0]["mimeType"] = m
		}
	} else if list, ok := raw["versions"].([]any); ok && len(list) > 0 {
		for _, v := range list {
			version, _ := v.(map[string]any)
			if version == nil {
				problems = append(problems, "every version must be an object with a file")
				continue
			}
			versions = append(versions, version)
		}
	} else {
		problems = append(problems, "a document needs a file, or versions each with a file")
	}
	item := map[string]any{}
	for k, v := range raw {
		switch k {
		case "file", "versions", "mimeType", "dossierKeys", "externalId":
		default:
			item[k] = v
		}
	}
	out := documentItem{item: item}
	var apiVersions []any
	for i, v := range versions {
		for k := range v {
			if !versionFields[k] {
				problems = append(problems, fmt.Sprintf("versions[%d]: unknown field %s", i, k))
			}
		}
		problems = append(problems, versionShapeProblems(fmt.Sprintf("versions[%d].", i), v)...)
		file, _ := v["file"].(string)
		if file == "" || filepath.IsAbs(file) || strings.HasPrefix(file, "/") || strings.Contains(file, "..") {
			problems = append(problems, fmt.Sprintf("versions[%d]: file must name a file inside the folder", i))
			continue
		}
		path := filepath.Join(d.dir, filepath.FromSlash(file))
		content, err := os.ReadFile(path)
		if err != nil {
			problems = append(problems, "no file "+file)
			continue
		}
		if len(content) == 0 {
			problems = append(problems, "file "+file+" is empty")
			continue
		}
		sum := sha256.Sum256(content)
		version := documentVersion{file: file, path: path, sha256: hex.EncodeToString(sum[:]), size: int64(len(content))}
		out.versions = append(out.versions, version)
		api := map[string]any{"sha256": version.sha256, "sizeBytes": version.size}
		for k, value := range v {
			if k != "file" {
				api[k] = value
			}
		}
		if _, ok := api["mimeType"]; !ok {
			api["mimeType"] = mediaType(file)
		}
		if _, ok := api["name"]; !ok {
			api["name"] = filepath.Base(filepath.FromSlash(file))
		}
		apiVersions = append(apiVersions, api)
	}
	item["versions"] = apiVersions
	id, _ := raw["externalId"].(string)
	if id == "" && len(versions) > 0 {
		id, _ = versions[0]["file"].(string)
	}
	out.externalID = idPrefix + id
	if len(out.externalID) > 255 {
		problems = append(problems, "externalId is longer than 255 characters")
	}
	item["externalId"] = out.externalID
	if _, ok := item["name"]; !ok && len(out.versions) > 0 {
		item["name"] = filepath.Base(filepath.FromSlash(out.versions[len(out.versions)-1].file))
	}
	if _, ok := item["stages"]; !ok {
		item["stages"] = map[string]any{"mode": d.stages}
	}
	if list, ok := raw["dossierKeys"].([]any); ok {
		relations, _ := item["relations"].(map[string]any)
		if relations == nil {
			relations = map[string]any{}
		}
		relations["dossierKeys"] = list
		item["relations"] = relations
	}
	// A dossier key the set does not declare must name a dossier the tenant has: only the tenant
	// knows, and it says so when the documents are declared.
	if known != nil {
		if t, ok := item["documentTypeKey"].(string); ok && known.DocumentTypes != nil && !known.DocumentTypes[t] {
			problems = append(problems, "the package declares no document type "+t)
		}
		if list, ok := item["taxonomyKeys"].([]any); ok && known.TaxonomyNodes != nil {
			for _, k := range list {
				if key, _ := k.(string); !known.TaxonomyNodes[key] {
					problems = append(problems, fmt.Sprintf("the package declares no taxonomy node %v", k))
				}
			}
		}
	}
	return out, problems
}

// The JSON kinds of a document line's fields, as the tenant reads them; a field of the wrong kind
// would make the tenant refuse the whole batch of documents it is declared in.
const (
	kindText    = "a text"
	kindObject  = "an object"
	kindList    = "a list"
	kindActor   = `an object {"id", "name"}`
	actorFields = "id, name"
)

var itemFieldKinds = map[string]string{"externalId": kindText, "file": kindText, "versions": kindList,
	"name": kindText, "mimeType": kindText, "folderId": kindText, "documentTypeKey": kindText,
	"metadata": kindObject, "taxonomyKeys": kindList, "dossierKeys": kindList, "original": kindObject,
	"history": kindList, "entities": kindList, "relations": kindObject, "access": kindList, "stages": kindObject}

// itemShapeProblems checks the kinds of a document's fields, its original and its history.
func itemShapeProblems(raw map[string]any) []string {
	var problems []string
	for _, k := range sortedKeys(raw) {
		if kind, known := itemFieldKinds[k]; known && !isKind(raw[k], kind) {
			problems = append(problems, k+" must be "+kind)
		}
	}
	if original, ok := raw["original"].(map[string]any); ok {
		problems = append(problems, fieldKinds("original.", original, map[string]string{
			"createdAt": kindText, "createdBy": kindActor, "modifiedAt": kindText, "modifiedBy": kindActor, "url": kindText})...)
	}
	if history, ok := raw["history"].([]any); ok {
		for i, e := range history {
			event, ok := e.(map[string]any)
			if !ok {
				problems = append(problems, fmt.Sprintf("history[%d] must be an object", i))
				continue
			}
			problems = append(problems, fieldKinds(fmt.Sprintf("history[%d].", i), event, map[string]string{
				"at": kindText, "actor": kindActor, "action": kindText, "detail": kindText})...)
		}
	}
	for _, list := range []string{"entities", "access"} {
		if entries, ok := raw[list].([]any); ok {
			for i, e := range entries {
				if _, ok := e.(map[string]any); !ok {
					problems = append(problems, fmt.Sprintf("%s[%d] must be an object", list, i))
				}
			}
		}
	}
	return problems
}

// versionShapeProblems checks a version's original and text.
func versionShapeProblems(at string, v map[string]any) []string {
	problems := fieldKinds(at, v, map[string]string{"file": kindText, "mimeType": kindText, "name": kindText,
		"original": kindObject, "text": kindObject})
	if original, ok := v["original"].(map[string]any); ok {
		problems = append(problems, fieldKinds(at+"original.", original, map[string]string{
			"createdAt": kindText, "author": kindActor, "label": kindText, "comment": kindText})...)
	}
	if text, ok := v["text"].(map[string]any); ok {
		problems = append(problems, fieldKinds(at+"text.", text, map[string]string{"language": kindText, "pages": kindList})...)
		if pages, ok := text["pages"].([]any); ok {
			for i, page := range pages {
				if _, ok := page.(string); !ok {
					problems = append(problems, fmt.Sprintf("%stext.pages[%d] must be a text", at, i))
				}
			}
		}
	}
	return problems
}

// fieldKinds checks the fields of an object that kinds names; null stands for a missing field.
func fieldKinds(at string, object map[string]any, kinds map[string]string) []string {
	var problems []string
	for _, k := range sortedKeys(object) {
		kind, known := kinds[k]
		if !known {
			continue
		}
		if !isKind(object[k], kind) {
			problems = append(problems, at+k+" must be "+kind)
			continue
		}
		if actor, ok := object[k].(map[string]any); ok && kind == kindActor {
			for _, f := range sortedKeys(actor) {
				if f != "id" && f != "name" {
					problems = append(problems, fmt.Sprintf("%s%s: unknown field %s (an actor has %s)", at, k, f, actorFields))
				} else if !isKind(actor[f], kindText) {
					problems = append(problems, at+k+"."+f+" must be a text")
				}
			}
		}
	}
	return problems
}

func isKind(value any, kind string) bool {
	if value == nil {
		return true
	}
	switch kind {
	case kindText:
		_, ok := value.(string)
		return ok
	case kindList:
		_, ok := value.([]any)
		return ok
	default:
		_, ok := value.(map[string]any)
		return ok
	}
}

func sortedKeys(object map[string]any) []string {
	keys := make([]string, 0, len(object))
	for k := range object {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// mediaType guesses a file's media type from its extension.
func mediaType(file string) string {
	ext := strings.ToLower(filepath.Ext(file))
	known := map[string]string{".md": "text/markdown", ".txt": "text/plain", ".pdf": "application/pdf",
		".typ": "text/plain", ".csv": "text/csv", ".json": "application/json", ".svg": "image/svg+xml",
		".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
		".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		".eml":  "message/rfc822", ".html": "text/html"}
	if t, ok := known[ext]; ok {
		return t
	}
	if t := mime.TypeByExtension(ext); t != "" {
		if i := strings.Index(t, ";"); i > 0 {
			t = t[:i]
		}
		return t
	}
	return "application/octet-stream"
}

// seedImportKey is the import key of a seeded set's content: the prefix names the set, so the
// tenant lists the set's imports by it.
func seedImportPrefix(set string) string {
	sum := sha256.Sum256([]byte(set))
	return "seed-docs-" + hex.EncodeToString(sum[:])[:12] + "-"
}

// documentPlan is what importing one set does; Import is the import that did it.
type documentPlan struct {
	Set       string `json:"set"`
	From      string `json:"from"`
	Mode      string `json:"mode"`
	Documents int    `json:"documents"`
	Dossiers  int    `json:"dossiers"`
	// Action is load (never imported), replace (another content was imported), resume (this
	// content's import did not finish), unchanged, or skip (mode once, imported before).
	Action string                       `json:"action"`
	Key    string                       `json:"importKey"`
	Import *tenant.DocumentImportStatus `json:"import,omitempty"`
	// Run is what this run did: the import's counts now less those it had when the run began
	// (a rerun of an unfinished import retries only what failed). Nil when nothing ran.
	Run    *tenant.DocumentImportCounts `json:"run,omitempty"`
	system string
	label  string
	loaded loadedSet
}

// planDocuments says what importing the set's content under key does, from the imports the
// tenant lists under prefix.
func planDocuments(client tenant.DocumentImports, d documentSet, loaded loadedSet, prefix, key, system string) (*documentPlan, error) {
	plan := &documentPlan{Set: d.name, From: d.from, Mode: d.mode, Documents: len(loaded.items), Dossiers: len(loaded.dossiers),
		Key: key, system: system, loaded: loaded, label: "Documents " + d.name}
	imports, err := client.DocumentImports(prefix, 50)
	if err != nil {
		return nil, err
	}
	committed := false
	var current *tenant.DocumentImportStatus
	for i, imp := range imports {
		if imp.Status == "COMMITTED" {
			committed = true
		}
		if imp.ImportKey == key {
			current = &imports[i]
		}
	}
	switch {
	case current != nil && current.Status == "COMMITTED":
		plan.Action = "unchanged"
		plan.Import = current
	case d.mode == seedOnce && committed:
		plan.Action = "skip"
	case current != nil && current.Status != "CANCELLED":
		plan.Action = "resume"
	case committed:
		plan.Action = "replace"
	default:
		plan.Action = "load"
	}
	return plan, nil
}

// applyDocuments runs the set's import: declares its dossiers and documents, sends the content
// the tenant still needs, commits and waits for the commit.
func (a app) applyDocuments(client tenant.DocumentImports, p *documentPlan, quiet bool) error {
	started, err := client.DocumentImportBegin(tenant.DocumentImportBegin{ImportKey: p.Key, SourceSystem: p.system, Label: p.label})
	if err != nil {
		return err
	}
	if started.Status == "CANCELLED" {
		return fmt.Errorf("documents %s: the import %s was cancelled; change the set or its key to import it again", p.Set, p.Key)
	}
	if started.Status != "COMMITTED" && started.Status != "COMMITTING" {
		pending, err := pendingDocuments(client, started, p.loaded.items)
		if err != nil {
			return fmt.Errorf("documents %s: %w", p.Set, err)
		}
		if err := a.declareDocuments(client, started.ID, p, pending, quiet); err != nil {
			return fmt.Errorf("documents %s: %w", p.Set, err)
		}
		if _, err := client.DocumentImportCommit(started.ID); err != nil {
			return fmt.Errorf("documents %s: %w", p.Set, err)
		}
	}
	done, err := a.awaitDocuments(client, started.ID, p.Set, quiet)
	p.Import = &done
	p.Run = runCounts(started.Counts, done.Counts)
	if err != nil {
		return fmt.Errorf("documents %s: %w", p.Set, err)
	}
	if done.Status != "COMMITTED" {
		reason := ""
		if done.Error != nil {
			reason = ": " + *done.Error
		}
		failed, _ := client.DocumentImportItems(started.ID, "FAILED", 0, 10)
		for _, item := range failed {
			for _, problem := range item.Problems {
				reason += fmt.Sprintf("\n  %s: %s %s %s", item.ExternalID, problem.Code, problem.Path, problem.Message)
			}
		}
		return fmt.Errorf("documents %s: the import is %s%s; run it again to retry the failed documents", p.Set, strings.ToLower(done.Status), reason)
	}
	return nil
}

// pendingDocuments is what a run declares: every document of the set, unless the import already
// holds them all. Its key names the set's content, so those it holds are these same manifests;
// then only the documents it has not committed are declared again, which tells the content they
// still need, and the commit retries them. A rerun of a large import thus reads a few pages
// instead of declaring everything. Nil means declare all.
func pendingDocuments(client tenant.DocumentImports, started tenant.DocumentImportStatus, items []documentItem) ([]documentItem, error) {
	if started.Counts.Items < len(items) || len(items) == 0 {
		return nil, nil
	}
	byID := map[string]documentItem{}
	for _, item := range items {
		byID[item.externalID] = item
	}
	pending := []documentItem{}
	for _, status := range []string{"DECLARED", "FAILED"} {
		for offset := 0; ; offset += documentsPage {
			page, err := client.DocumentImportItems(started.ID, status, offset, documentsPage)
			if err != nil {
				return nil, err
			}
			for _, listed := range page {
				if item, ok := byID[listed.ExternalID]; ok {
					pending = append(pending, item)
				}
			}
			if len(page) < documentsPage {
				break
			}
		}
	}
	return pending, nil
}

// documentsPage is how many items one listing call asks for (the tenant gives at most 1000).
const documentsPage = 1000

func (a app) declareDocuments(client tenant.DocumentImports, importID string, p *documentPlan, pending []documentItem, quiet bool) error {
	items := p.loaded.items
	if pending != nil {
		if len(pending) == 0 {
			return nil
		}
		items = pending
	}
	byID := map[string]documentItem{}
	for _, item := range items {
		byID[item.externalID] = item
	}
	var rejected []string
	sent := 0
	started := time.Now()
	for start := 0; start < len(items) || start == 0; start += documentsBatch {
		end := min(start+documentsBatch, len(items))
		request := tenant.DocumentImportDeclare{}
		if start == 0 {
			request.Dossiers = p.loaded.dossiers
		}
		for _, item := range items[start:end] {
			request.Items = append(request.Items, item.item)
		}
		var uploads []upload
		result, err := client.DocumentImportDeclare(importID, request)
		if err != nil {
			return namedDeclareError(err, items[start:end])
		}
		for _, r := range result.Items {
			if r.Status == "REJECTED" {
				for _, problem := range r.Problems {
					rejected = append(rejected, fmt.Sprintf("%s (%s line %d): %s %s %s", r.ExternalID, documentsFile, byID[r.ExternalID].line, problem.Code, problem.Path, problem.Message))
				}
				continue
			}
			item := byID[r.ExternalID]
			for _, v := range r.Versions {
				if !v.ContentNeeded {
					continue
				}
				if v.VersionNo < 1 || v.VersionNo > len(item.versions) || v.UploadURL == "" {
					return fmt.Errorf("the tenant asks for version %d of %s, which the set does not have", v.VersionNo, r.ExternalID)
				}
				uploads = append(uploads, upload{item.versions[v.VersionNo-1], v.UploadURL})
			}
		}
		if err := sendContent(client, uploads); err != nil {
			return err
		}
		sent += len(uploads)
		uploads = uploads[:0]
		if !quiet && len(items) > documentsBatch {
			fmt.Fprintf(a.err, "documents %s: declared %d of %d, sent %d file(s), %s\n", p.Set, end, len(items), sent, time.Since(started).Round(time.Second))
		}
		if end >= len(items) {
			break
		}
	}
	if len(rejected) > 0 {
		return fmt.Errorf("the tenant refused %d document(s); nothing was committed:\n  %s", len(rejected), strings.Join(rejected, "\n  "))
	}
	if !quiet && sent > 0 {
		fmt.Fprintf(a.err, "documents %s: sent %d file(s)\n", p.Set, sent)
	}
	return nil
}

// declaredItemIndex finds the item a refusal names by its place in the batch: "items[3].name".
var declaredItemIndex = regexp.MustCompile(`\bitems\[(\d+)\]`)

// namedDeclareError adds the document and its line to a refusal that names an item of the batch
// by its index, as the tenant does for an item of the wrong shape.
func namedDeclareError(err error, batch []documentItem) error {
	var refused *tenant.Error
	if !errors.As(err, &refused) {
		return err
	}
	m := declaredItemIndex.FindStringSubmatch(refused.Message)
	if m == nil {
		return err
	}
	i, convErr := strconv.Atoi(m[1])
	if convErr != nil || i >= len(batch) {
		return err
	}
	named := *refused
	named.Message = fmt.Sprintf("%s\n  the document is %s (%s line %d)", refused.Message, batch[i].externalID, documentsFile, batch[i].line)
	return &named
}

type upload struct {
	version documentVersion
	url     string
}

// sendContent sends the files, documentsUploads at once; the first failure stops the rest.
func sendContent(client tenant.DocumentImports, uploads []upload) error {
	next := make(chan upload)
	var failure error
	var once sync.Once
	var wg sync.WaitGroup
	done := make(chan struct{})
	for range min(documentsUploads, len(uploads)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range next {
				content, err := os.ReadFile(u.version.path)
				if err == nil {
					err = sendOne(client, u.url, content)
				}
				if err != nil {
					once.Do(func() { failure = fmt.Errorf("%s: %w", u.version.file, err); close(done) })
				}
			}
		}()
	}
feed:
	for _, u := range uploads {
		select {
		case next <- u:
		case <-done:
			break feed
		}
	}
	close(next)
	wg.Wait()
	return failure
}

// sendOne sends one file, again while the tenant API is unavailable for a moment (a pod rolling,
// a busy database): staging is idempotent, so a repeat never stores a version twice. It gives up
// after documentsUnavailable.
func sendOne(client tenant.DocumentImports, url string, content []byte) error {
	started := time.Now()
	wait := documentsRetry
	for {
		err := client.DocumentImportContent(url, content)
		if err == nil || !tenant.Transient(err) || time.Since(started) >= documentsUnavailable {
			return err
		}
		time.Sleep(wait)
		wait = min(2*wait, 15*time.Second)
	}
}

// documentsRetry is the first pause before a failed upload is sent again; tests shorten it.
var documentsRetry = time.Second

// documentsPoll is how often a commit is looked at; tests shorten it.
var documentsPoll = time.Second

// documentsUnavailable is how long the poll waits for a tenant API that does not answer.
var documentsUnavailable = 5 * time.Minute

func (a app) awaitDocuments(client tenant.DocumentImports, importID, set string, quiet bool) (tenant.DocumentImportStatus, error) {
	started := time.Now()
	deadline := started.Add(2 * time.Hour)
	reported := started
	var unavailableSince time.Time
	for {
		status, err := client.DocumentImportStatus(importID)
		// The commit runs in the tenant's workers; a tenant API that is briefly unavailable (its
		// pods roll) does not stop it, so the poll waits for it a while.
		if err != nil && tenant.Transient(err) && (unavailableSince.IsZero() || time.Since(unavailableSince) < documentsUnavailable) {
			if unavailableSince.IsZero() {
				unavailableSince = time.Now()
			}
			time.Sleep(documentsPoll)
			continue
		}
		unavailableSince = time.Time{}
		if err != nil || (status.Status != "COMMITTING" && status.Status != "OPEN") {
			return status, err
		}
		// A long commit is looked at less often: reading the status counts every item.
		wait := documentsPoll
		if time.Since(started) > 30*time.Second {
			wait = 5 * documentsPoll
		}
		if !quiet && time.Since(reported) >= 15*time.Second {
			reported = time.Now()
			c := status.Counts
			fmt.Fprintf(a.err, "documents %s: committed %d of %d, %d failed, %s\n", set, c.Committed+c.Unchanged, c.Items, c.Failed, time.Since(started).Round(time.Second))
		}
		if time.Now().After(deadline) {
			return status, errors.New("the import is still committing; run the command again to follow it")
		}
		time.Sleep(wait)
	}
}

// runCounts is what one run did to an import that held before when it began. Failures are the
// import's current ones: an item that failed before and committed now is no longer counted.
func runCounts(before, after tenant.DocumentImportCounts) *tenant.DocumentImportCounts {
	return &tenant.DocumentImportCounts{
		Items:     after.Items,
		Committed: max(0, after.Committed-before.Committed),
		Unchanged: max(0, after.Unchanged-before.Unchanged),
		Failed:    after.Failed,
	}
}

// printDocumentPlans writes the plan, or what was done, one line per set.
func (a app) printDocumentPlans(plans []*documentPlan, applied bool) {
	for _, p := range plans {
		dossiers := ""
		if p.Dossiers > 0 {
			dossiers = fmt.Sprintf(" and %d dossier(s)", p.Dossiers)
		}
		switch {
		case p.Action == "unchanged":
			fmt.Fprintf(a.out, "documents %s (%s, from %s): unchanged (%d documents)\n", p.Set, p.Mode, p.From, p.Documents)
		case p.Action == "skip":
			fmt.Fprintf(a.out, "documents %s (%s, from %s): skipped, imported before (mode once)\n", p.Set, p.Mode, p.From)
		case applied && p.Import != nil:
			c := p.Import.Counts
			r := p.Run
			if r == nil {
				r = &c
			}
			fmt.Fprintf(a.out, "documents %s (%s, from %s): imported, %d created or updated, %d unchanged, %d failed\n", p.Set, p.Mode, p.From, r.Committed, r.Unchanged, r.Failed)
			// A rerun of the same import: say what the import holds besides what this run did.
			if r.Committed != c.Committed || r.Unchanged != c.Unchanged {
				fmt.Fprintf(a.out, "  the import holds %d document(s): %d created or updated, %d unchanged (earlier runs included)\n", c.Committed+c.Unchanged, c.Committed, c.Unchanged)
			}
		case p.Action == "load":
			fmt.Fprintf(a.out, "documents %s (%s, from %s):\n  + would import %d document(s)%s\n", p.Set, p.Mode, p.From, p.Documents, dossiers)
		case p.Action == "replace":
			fmt.Fprintf(a.out, "documents %s (%s, from %s):\n  ~ the set changed: would import its %d document(s)%s again (changed ones are updated)\n", p.Set, p.Mode, p.From, p.Documents, dossiers)
		case p.Action == "resume":
			fmt.Fprintf(a.out, "documents %s (%s, from %s):\n  > would finish the import of its %d document(s)%s\n", p.Set, p.Mode, p.From, p.Documents, dossiers)
		}
	}
}

func documentChanges(plans []*documentPlan) int {
	n := 0
	for _, p := range plans {
		if p.Action == "load" || p.Action == "replace" || p.Action == "resume" {
			n++
		}
	}
	return n
}

// seedDocumentCheck reads every seeded document set and checks it against the package.
func (p *project) seedDocumentCheck(report *check.Report) ([]documentSet, map[string]loadedSet, []check.Issue) {
	sets, issues := p.seedDocumentSets()
	loaded := map[string]loadedSet{}
	var out []documentSet
	for _, d := range sets {
		set, found := d.load(d.name+"/", report)
		issues = append(issues, found...)
		if len(found) == 0 {
			loaded[d.name] = set
			out = append(out, d)
		}
	}
	return out, loaded, issues
}
