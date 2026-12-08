package check

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Catalogs are the platform catalogs a kit ships in catalogs/: the actions a BPMN service task or a
// schedule runs and the tools an agent can be granted. A name missing from them is a warning, not
// an error: the kit describes one platform release, and the tenant's own catalog is authoritative.
type Catalogs struct {
	actions map[string]bool
	tools   []string
	icons   map[string]bool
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
	var icons struct {
		Icons []struct{ Key string } `json:"icons"`
	}
	if data, err := fs.ReadFile(docs, "catalogs/icons.json"); err == nil && json.Unmarshal(data, &icons) == nil && len(icons.Icons) > 0 {
		c.icons = map[string]bool{}
		for _, icon := range icons.Icons {
			c.icons[icon.Key] = true
		}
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

// checkIcons warns about an icon key the kit's icon catalog does not list: the workspace then
// shows a default icon without saying so. Services have a closed list their schema checks.
func (r *run) checkIcons(file, at string, value any) {
	if r.c.catalogs == nil || r.c.catalogs.icons == nil {
		return
	}
	switch v := value.(type) {
	case map[string]any:
		for name, child := range v {
			if icon, ok := child.(string); ok && name == "icon" && icon != "" && !r.c.catalogs.icons[icon] {
				r.issues = append(r.issues, Issue{File: r.name(file), Path: at + "/icon", Keyword: "catalog",
					Message: "unknown icon key " + icon + ": the workspace shows a default icon instead; catalogs/icons.json lists the keys" +
						r.c.catalogs.nearIcons(icon), Severity: Warning})
				continue
			}
			r.checkIcons(file, at+"/"+name, child)
		}
	case []any:
		for i, child := range v {
			r.checkIcons(file, at+"/"+strconv.Itoa(i), child)
		}
	}
}

// nearIcons suggests the catalog keys that share most words with an unknown one ("folder"
// gives folder-open, "check-circle" gives circle-check), or nothing.
func (c *Catalogs) nearIcons(unknown string) string {
	words := map[string]bool{}
	for _, w := range strings.Split(unknown, "-") {
		words[w] = true
	}
	best, found := 0, []string{}
	for key := range c.icons {
		shared := 0
		for _, w := range strings.Split(key, "-") {
			if words[w] {
				shared++
			}
		}
		switch {
		case shared == 0 || shared < best:
		case shared > best:
			best, found = shared, []string{key}
		default:
			found = append(found, key)
		}
	}
	if len(found) == 0 || len(found) > 4 {
		return ""
	}
	sort.Strings(found)
	return " (did you mean " + strings.Join(found, " or ") + "?)"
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
