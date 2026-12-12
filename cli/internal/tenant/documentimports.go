package tenant

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
)

// DocumentImports creates documents through the tenant's document import API, as a tenant
// administrator; HTTP implements it. An import is begun with an idempotency key (the same key
// finds the same import), its items are declared, the content each declared version still needs
// is sent, and the commit runs in the tenant's workers.
type DocumentImports interface {
	DocumentImportBegin(request DocumentImportBegin) (DocumentImportStatus, error)
	// DocumentImports lists the imports whose key starts with keyPrefix, newest first.
	DocumentImports(keyPrefix string, limit int) ([]DocumentImportStatus, error)
	DocumentImportDeclare(importID string, request DocumentImportDeclare) (DocumentImportDeclared, error)
	// DocumentImportContent sends a version's content to the uploadUrl its declaration returned.
	DocumentImportContent(uploadURL string, body []byte) error
	DocumentImportCommit(importID string) (DocumentImportStatus, error)
	DocumentImportStatus(importID string) (DocumentImportStatus, error)
	// DocumentImportItems lists an import's items from offset (at most 1000 at once), those in
	// status only when it is not empty.
	DocumentImportItems(importID, status string, offset, limit int) ([]DocumentImportItem, error)
}

type DocumentImportBegin struct {
	ImportKey    string `json:"importKey"`
	SourceSystem string `json:"sourceSystem"`
	Label        string `json:"label,omitempty"`
}

type DocumentImportCounts struct {
	Items          int `json:"items"`
	Declared       int `json:"declared"`
	Committed      int `json:"committed"`
	Unchanged      int `json:"unchanged"`
	Failed         int `json:"failed"`
	ContentPending int `json:"contentPending"`
}

type DocumentImportStatus struct {
	ID           string               `json:"id"`
	ImportKey    string               `json:"importKey"`
	SourceSystem string               `json:"sourceSystem"`
	Label        string               `json:"label"`
	Status       string               `json:"status"`
	Counts       DocumentImportCounts `json:"counts"`
	CreatedAt    *string              `json:"createdAt"`
	CommittedAt  *string              `json:"committedAt"`
	Error        *string              `json:"error"`
}

// DocumentImportDeclare carries the item manifests as the API takes them, and the dossiers the
// import creates.
type DocumentImportDeclare struct {
	Items    []map[string]any `json:"items"`
	Dossiers []map[string]any `json:"dossiers,omitempty"`
}

type DocumentImportProblem struct {
	Path    string `json:"path"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type DocumentImportVersion struct {
	VersionNo     int    `json:"versionNo"`
	ContentNeeded bool   `json:"contentNeeded"`
	UploadURL     string `json:"uploadUrl"`
}

type DocumentImportItemResult struct {
	ExternalID string                  `json:"externalId"`
	FileID     *string                 `json:"fileId"`
	Status     string                  `json:"status"`
	Versions   []DocumentImportVersion `json:"versions"`
	Problems   []DocumentImportProblem `json:"problems"`
}

type DocumentImportDeclared struct {
	Items []DocumentImportItemResult `json:"items"`
}

type DocumentImportItem struct {
	ExternalID     string                  `json:"externalId"`
	FileID         *string                 `json:"fileId"`
	Status         string                  `json:"status"`
	ContentPending int                     `json:"contentPending"`
	Problems       []DocumentImportProblem `json:"problems"`
}

func (t HTTP) DocumentImportBegin(request DocumentImportBegin) (DocumentImportStatus, error) {
	data, _ := json.Marshal(request)
	r, err := t.call("POST", "/document-imports", data, "application/json", nil)
	if err != nil {
		return DocumentImportStatus{}, err
	}
	var status DocumentImportStatus
	return status, decoded(r, "Starting the document import", &status)
}

func (t HTTP) DocumentImports(keyPrefix string, limit int) ([]DocumentImportStatus, error) {
	r, err := t.call("GET", "/document-imports?keyPrefix="+url.QueryEscape(keyPrefix)+"&limit="+strconv.Itoa(limit), nil, "", nil)
	if err != nil {
		return nil, err
	}
	var list []DocumentImportStatus
	return list, decoded(r, "Listing document imports", &list)
}

func (t HTTP) DocumentImportDeclare(importID string, request DocumentImportDeclare) (DocumentImportDeclared, error) {
	data, err := json.Marshal(request)
	if err != nil {
		return DocumentImportDeclared{}, err
	}
	r, err := t.call("POST", "/document-imports/"+url.PathEscape(importID)+"/items", data, "application/json", nil)
	if err != nil {
		return DocumentImportDeclared{}, err
	}
	var result DocumentImportDeclared
	return result, decoded(r, "Declaring documents", &result)
}

func (t HTTP) DocumentImportContent(uploadURL string, body []byte) error {
	// The tenant names the path from its API root (/api/v1/document-imports/...); APIURL ends there.
	i := strings.Index(uploadURL, "/document-imports/")
	if i < 0 {
		return &Error{Message: "The tenant returned no usable upload address: " + uploadURL}
	}
	r, err := t.call("PUT", uploadURL[i:], body, "application/octet-stream", nil)
	if err != nil {
		return err
	}
	return decoded(r, "Sending document content", nil)
}

func (t HTTP) DocumentImportCommit(importID string) (DocumentImportStatus, error) {
	r, err := t.call("POST", "/document-imports/"+url.PathEscape(importID)+"/commit", nil, "", nil)
	if err != nil {
		return DocumentImportStatus{}, err
	}
	var status DocumentImportStatus
	return status, decoded(r, "Committing the document import", &status)
}

func (t HTTP) DocumentImportStatus(importID string) (DocumentImportStatus, error) {
	r, err := t.call("GET", "/document-imports/"+url.PathEscape(importID), nil, "", nil)
	if err != nil {
		return DocumentImportStatus{}, err
	}
	var status DocumentImportStatus
	return status, decoded(r, "Reading the document import", &status)
}

func (t HTTP) DocumentImportItems(importID, status string, offset, limit int) ([]DocumentImportItem, error) {
	path := "/document-imports/" + url.PathEscape(importID) + "/items?limit=" + strconv.Itoa(limit)
	if offset > 0 {
		path += "&offset=" + strconv.Itoa(offset)
	}
	if status != "" {
		path += "&status=" + url.QueryEscape(status)
	}
	r, err := t.call("GET", path, nil, "", nil)
	if err != nil {
		return nil, err
	}
	var list []DocumentImportItem
	return list, decoded(r, "Listing the import's documents", &list)
}
