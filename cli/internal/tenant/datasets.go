package tenant

import (
	"encoding/json"
	"net/url"
	"strconv"
)

// Datasets reads and loads a tenant's datasets as the signed-in user; HTTP implements it.
// Queries run read-only with the user's access; imports need dataset write access.
type Datasets interface {
	DatasetList() ([]DatasetInfo, error)
	DatasetTable(dataset, table string) (TableInfo, error)
	// DatasetSQL runs a SELECT over the tenant's dataset tables; DatasetNamed a declared query.
	DatasetSQL(sql string, params map[string]any, rowLimit int) (QueryResult, error)
	DatasetNamed(dataset, name string, params map[string]any, rowLimit int) (QueryResult, error)
	ImportBegin(dataset, table string, request ImportRequest) (ImportStatus, error)
	ImportBatch(importID string, seq int, contentType string, body []byte) (BatchResult, error)
	// ImportCommit commits an import; a large one is committed by a worker and comes back
	// COMMITTING, and ImportStatus follows it.
	ImportCommit(importID string) (ImportStatus, error)
	ImportStatus(importID string) (ImportStatus, error)
	ImportAbort(importID string) (ImportStatus, error)
	// Imports lists a table's latest imports, newest first.
	Imports(dataset, table string, limit int) ([]ImportStatus, error)
}

type TableInfo struct {
	Dataset      string   `json:"dataset"`
	Name         string   `json:"name"`
	Key          []string `json:"key"`
	RowCount     int64    `json:"rowCount"`
	Status       string   `json:"status"`
	LastImportAt *string  `json:"lastImportAt"`
	Columns      []struct {
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"columns"`
}

type DatasetInfo struct {
	Key    string      `json:"key"`
	Tables []TableInfo `json:"tables"`
}

type QueryResult struct {
	Columns []struct {
		Name string `json:"name"`
		Type string `json:"type"`
	} `json:"columns"`
	Rows      [][]any         `json:"rows"`
	RowCount  int             `json:"rowCount"`
	Truncated bool            `json:"truncated"`
	ElapsedMs int64           `json:"elapsedMs"`
	Raw       json.RawMessage `json:"-"`
}

type CsvFormat struct {
	Delimiter string `json:"delimiter,omitempty"`
	Header    bool   `json:"header"`
	NullToken string `json:"nullToken"`
}

type ImportRequest struct {
	Mode           string     `json:"mode"`
	IdempotencyKey string     `json:"idempotencyKey"`
	Csv            *CsvFormat `json:"csv,omitempty"`
	MaxRejected    *int       `json:"maxRejected,omitempty"`
}

type RowError struct {
	Line   int64  `json:"line"`
	Column string `json:"column"`
	Reason string `json:"reason"`
}

type BatchResult struct {
	Status    string     `json:"status"`
	Received  int        `json:"received"`
	Rejected  int        `json:"rejected"`
	Duplicate bool       `json:"duplicate"`
	Errors    []RowError `json:"errors"`
}

type ImportStatus struct {
	ID           string     `json:"id"`
	Dataset      string     `json:"dataset"`
	Table        string     `json:"table"`
	Mode         string     `json:"mode"`
	Status       string     `json:"status"`
	Received     int64      `json:"received"`
	Inserted     int64      `json:"inserted"`
	Updated      int64      `json:"updated"`
	Unchanged    int64      `json:"unchanged"`
	Rejected     int64      `json:"rejected"`
	Deleted      int64      `json:"deleted"`
	ErrorSamples []RowError `json:"errorSamples"`
	// CommitError says why a worker could not commit the import, which stays COMMITTING.
	CommitError *string `json:"commitError"`
	// IdempotencyKey is the key the import began with; CommittedAt when it was committed.
	IdempotencyKey string          `json:"idempotencyKey"`
	CommittedAt    *string         `json:"committedAt"`
	Raw            json.RawMessage `json:"-"`
}

func (t HTTP) DatasetList() ([]DatasetInfo, error) {
	r, err := t.call("GET", "/datasets", nil, "", nil)
	if err != nil {
		return nil, err
	}
	var list []DatasetInfo
	return list, decoded(r, "Listing datasets", &list)
}

func (t HTTP) DatasetTable(dataset, table string) (TableInfo, error) {
	r, err := t.call("GET", "/datasets/"+url.PathEscape(dataset)+"/tables/"+url.PathEscape(table), nil, "", nil)
	if err != nil {
		return TableInfo{}, err
	}
	var info TableInfo
	return info, decoded(r, "Reading table "+dataset+"."+table, &info)
}

func (t HTTP) query(path, what string, body map[string]any) (QueryResult, error) {
	data, _ := json.Marshal(body)
	r, err := t.call("POST", path, data, "application/json", nil)
	if err != nil {
		return QueryResult{}, err
	}
	var result QueryResult
	if err := decoded(r, what, &result); err != nil {
		return QueryResult{}, err
	}
	result.Raw = r.body
	return result, nil
}

func (t HTTP) DatasetSQL(sql string, params map[string]any, rowLimit int) (QueryResult, error) {
	return t.query("/datasets/query", "Dataset SQL", map[string]any{"sql": sql, "params": params, "rowLimit": rowLimit})
}

func (t HTTP) DatasetNamed(dataset, name string, params map[string]any, rowLimit int) (QueryResult, error) {
	return t.query("/datasets/"+url.PathEscape(dataset)+"/queries/"+url.PathEscape(name),
		"Query "+dataset+"."+name, map[string]any{"params": params, "rowLimit": rowLimit})
}

func (t HTTP) ImportBegin(dataset, table string, request ImportRequest) (ImportStatus, error) {
	data, _ := json.Marshal(request)
	r, err := t.call("POST", "/datasets/"+url.PathEscape(dataset)+"/tables/"+url.PathEscape(table)+"/imports", data, "application/json", nil)
	if err != nil {
		return ImportStatus{}, err
	}
	return importStatus(r, "Starting the import")
}

func (t HTTP) ImportBatch(importID string, seq int, contentType string, body []byte) (BatchResult, error) {
	r, err := t.call("PUT", "/datasets/imports/"+url.PathEscape(importID)+"/batches/"+strconv.Itoa(seq), body, contentType, nil)
	if err != nil {
		return BatchResult{}, err
	}
	var result BatchResult
	return result, decoded(r, "Sending rows", &result)
}

func (t HTTP) ImportCommit(importID string) (ImportStatus, error) {
	r, err := t.call("POST", "/datasets/imports/"+url.PathEscape(importID)+"/commit", nil, "", nil)
	if err != nil {
		return ImportStatus{}, err
	}
	return importStatus(r, "Committing the import")
}

func (t HTTP) ImportStatus(importID string) (ImportStatus, error) {
	r, err := t.call("GET", "/datasets/imports/"+url.PathEscape(importID), nil, "", nil)
	if err != nil {
		return ImportStatus{}, err
	}
	return importStatus(r, "Reading the import")
}

func (t HTTP) ImportAbort(importID string) (ImportStatus, error) {
	r, err := t.call("DELETE", "/datasets/imports/"+url.PathEscape(importID), nil, "", nil)
	if err != nil {
		return ImportStatus{}, err
	}
	return importStatus(r, "Abandoning the import")
}

func (t HTTP) Imports(dataset, table string, limit int) ([]ImportStatus, error) {
	r, err := t.call("GET", "/datasets/"+url.PathEscape(dataset)+"/imports?table="+url.QueryEscape(table)+"&limit="+strconv.Itoa(limit), nil, "", nil)
	if err != nil {
		return nil, err
	}
	var list []ImportStatus
	return list, decoded(r, "Listing the imports of "+dataset+"."+table, &list)
}

func importStatus(r response, what string) (ImportStatus, error) {
	var status ImportStatus
	if err := decoded(r, what, &status); err != nil {
		return ImportStatus{}, err
	}
	status.Raw = r.body
	return status, nil
}

// Feeds lists a tenant's dataset feeds and asks for their runs (dataset administrators only).
type Feeds interface {
	FeedList(dataset string) ([]FeedInfo, error)
	FeedRun(dataset, feed string, dryRun bool) (FeedRun, error)
	FeedRunStatus(id string) (FeedRun, error)
	FeedRuns(dataset, feed string, limit int) ([]FeedRun, error)
}

type FeedRun struct {
	ID         string           `json:"id"`
	Dataset    string           `json:"dataset"`
	Feed       string           `json:"feed"`
	Trigger    string           `json:"trigger"`
	DryRun     bool             `json:"dryRun"`
	Status     string           `json:"status"`
	ImportID   *string          `json:"importId"`
	Received   int64            `json:"received"`
	Inserted   int64            `json:"inserted"`
	Updated    int64            `json:"updated"`
	Unchanged  int64            `json:"unchanged"`
	Rejected   int64            `json:"rejected"`
	Deleted    int64            `json:"deleted"`
	Error      *string          `json:"error"`
	Preview    []map[string]any `json:"preview"`
	CreatedAt  *string          `json:"createdAt"`
	StartedAt  *string          `json:"startedAt"`
	FinishedAt *string          `json:"finishedAt"`
}

type FeedInfo struct {
	Dataset       string   `json:"dataset"`
	Key           string   `json:"key"`
	Table         string   `json:"table"`
	Mode          string   `json:"mode"`
	ConnectionKey string   `json:"connectionKey"`
	LastRun       *FeedRun `json:"lastRun"`
}

func (t HTTP) FeedList(dataset string) ([]FeedInfo, error) {
	path := "/datasets/feeds"
	if dataset != "" {
		path += "?dataset=" + url.QueryEscape(dataset)
	}
	r, err := t.call("GET", path, nil, "", nil)
	if err != nil {
		return nil, err
	}
	var list []FeedInfo
	return list, decoded(r, "Listing feeds", &list)
}

func (t HTTP) FeedRun(dataset, feed string, dryRun bool) (FeedRun, error) {
	data, _ := json.Marshal(map[string]any{"dryRun": dryRun})
	r, err := t.call("POST", "/datasets/"+url.PathEscape(dataset)+"/feeds/"+url.PathEscape(feed)+"/runs", data, "application/json", nil)
	if err != nil {
		return FeedRun{}, err
	}
	var run FeedRun
	return run, decoded(r, "Asking for a run of "+dataset+"."+feed, &run)
}

func (t HTTP) FeedRunStatus(id string) (FeedRun, error) {
	r, err := t.call("GET", "/datasets/feed-runs/"+url.PathEscape(id), nil, "", nil)
	if err != nil {
		return FeedRun{}, err
	}
	var run FeedRun
	return run, decoded(r, "Reading the run", &run)
}

func (t HTTP) FeedRuns(dataset, feed string, limit int) ([]FeedRun, error) {
	r, err := t.call("GET", "/datasets/"+url.PathEscape(dataset)+"/feeds/"+url.PathEscape(feed)+"/runs?limit="+strconv.Itoa(limit), nil, "", nil)
	if err != nil {
		return nil, err
	}
	var runs []FeedRun
	return runs, decoded(r, "Listing runs", &runs)
}
