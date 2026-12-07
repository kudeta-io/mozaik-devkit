package check

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Catalogs are the platform catalogs a kit ships in catalogs/: the actions a BPMN service task or a
// schedule runs and the tools an agent can be granted. A name missing from them is a warning, not
// an error: the kit describes one platform release, and the tenant's own catalog is authoritative.
type Catalogs struct {
	actions map[string]bool
	tools   []string
}

// LoadCatalogs reads catalogs/ from a kit's documentation. A kit without them yields nil, and the
// check then skips these warnings.
func LoadCatalogs(docs fs.FS) (*Catalogs, error) {
	var actions struct {
		Actions []struct{ Key string } `json:"actions"`
	}
	var tools struct {
		Tools []struct{ Name, LegacyName string } `json:"tools"`
	}
	for name, target := range map[string]any{"catalogs/workflow-actions.json": &actions, "catalogs/agent-tools.json": &tools} {
		data, err := fs.ReadFile(docs, name)
		if err != nil {
			return nil, nil
		}
		if err := json.Unmarshal(data, target); err != nil {
			return nil, err
		}
	}
	c := &Catalogs{actions: map[string]bool{}}
	for _, action := range actions.Actions {
		c.actions[action.Key] = true
	}
	for _, tool := range tools.Tools {
		c.tools = append(c.tools, tool.Name, tool.LegacyName)
	}
	return c, nil
}

// WithCatalogs makes Package warn about action keys and tool rules the catalogs do not know.
func (c *Contracts) WithCatalogs(catalogs *Catalogs) *Contracts {
	c.catalogs = catalogs
	return c
}

const catalogHint = "; the kit's catalogs/ do not list it. Check the tenant's catalog (list_workflow_actions, agent tools) before relying on it"

func (r *run) checkActionKey(file, at, key string) {
	if r.c.catalogs == nil || key == "" || r.c.catalogs.actions[key] {
		return
	}
	r.issues = append(r.issues, Issue{File: r.name(file), Path: at, Keyword: "catalog",
		Message: "unknown platform action " + key + catalogHint, Severity: Warning})
}

// checkTools warns about an agent's enabledTools rule that matches no known tool. Rules are
// dotted names: * matches one segment, a trailing ** the rest, a leading ! denies (AgentToolRules).
func (r *run) checkTools(file string, agent map[string]any) {
	if r.c.catalogs == nil {
		return
	}
	rules, _ := agent["enabledTools"].([]any)
	for i, item := range rules {
		rule, _ := item.(string)
		pattern := strings.TrimPrefix(rule, "!")
		if pattern == "" || pattern == "*" || pattern == "**" || strings.HasPrefix(pattern, "mcp.") {
			continue // every built-in tool, or a tool of an external MCP server
		}
		matched := false
		for _, tool := range r.c.catalogs.tools {
			if toolMatches(pattern, tool) {
				matched = true
				break
			}
		}
		if !matched {
			r.issues = append(r.issues, Issue{File: r.name(file), Path: "/enabledTools/" + strconv.Itoa(i), Keyword: "catalog",
				Message: "tool rule " + rule + " matches no agent tool" + catalogHint, Severity: Warning})
		}
	}
}

func toolMatches(pattern, tool string) bool {
	p, t := strings.Split(pattern, "."), strings.Split(tool, ".")
	for i, segment := range p {
		if segment == "**" {
			return true // as the runtime's AgentToolRules: the rest, if any
		}
		if i >= len(t) || (segment != "*" && segment != t[i]) {
			return false
		}
	}
	return len(p) == len(t)
}

var bpmnAction = regexp.MustCompile(`<mozaik:action\b[^>]*\bkey="([^"]+)"`)

// checkProcessActions warns about service-task action keys in a module's BPMN resources.
func (r *run) checkProcessActions(folder string) {
	if r.c.catalogs == nil {
		return
	}
	filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !(strings.HasSuffix(path, ".bpmn") || strings.HasSuffix(path, ".bpmn20.xml")) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for _, match := range bpmnAction.FindAllStringSubmatch(string(data), -1) {
			r.checkActionKey(path, "", match[1])
		}
		return nil
	})
}
