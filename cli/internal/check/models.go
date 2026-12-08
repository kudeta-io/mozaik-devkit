package check

import (
	"encoding/xml"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// modelFile reports whether path is a BPMN, CMMN or DMN model the workflow engine deploys.
func modelFile(path string) bool {
	for _, suffix := range []string{".bpmn", ".bpmn20.xml", ".cmmn", ".cmmn.xml", ".dmn", ".dmn11.xml"} {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

// checkModels reports model files the engine refuses to deploy for their XML alone: one that
// does not parse, and an element id used twice. The engine checks ids across the whole file (an
// element inside a sub-process shares them with the rest), and the tenant's validation does not
// catch a repeated id, so the activation fails while it deploys.
func (r *run) checkModels(folder string) {
	filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !modelFile(path) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for _, message := range modelProblems(data) {
			r.add(path, "", "model", message)
		}
		if strings.HasSuffix(path, ".cmmn") || strings.HasSuffix(path, ".cmmn.xml") {
			for _, message := range humanTaskAssignments(data) {
				r.add(path, "", "model", message)
			}
		}
		var warnings []string
		if strings.HasSuffix(path, ".bpmn") || strings.HasSuffix(path, ".bpmn20.xml") {
			warnings = loopedActions(data)
		}
		if strings.HasSuffix(path, ".cmmn") || strings.HasSuffix(path, ".cmmn.xml") {
			warnings = unmappedDecisions(data)
		}
		for _, message := range warnings {
			r.issues = append(r.issues, Issue{File: r.name(path), Keyword: "model", Message: message, Severity: Warning})
		}
		return nil
	})
}

func modelProblems(data []byte) []string {
	decoder := xml.NewDecoder(strings.NewReader(string(data)))
	seen := map[string]string{}
	var problems []string
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return problems
		}
		if err != nil {
			return append(problems, "not well-formed XML: "+err.Error())
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		for _, attr := range start.Attr {
			if attr.Name.Local != "id" || attr.Name.Space != "" {
				continue
			}
			if first, dup := seen[attr.Value]; dup {
				problems = append(problems, "the id "+attr.Value+" is used by a "+first+" and a "+start.Name.Local+
					"; ids must be unique in the whole file, sub-processes and stages included (the engine refuses to deploy it)")
				continue
			}
			seen[attr.Value] = start.Name.Local
		}
	}
}

// bpmnNode is an element of a BPMN file, as far as loopedActions needs it.
type bpmnNode struct {
	XMLName  xml.Name
	ID       string     `xml:"id,attr"`
	Source   string     `xml:"sourceRef,attr"`
	Target   string     `xml:"targetRef,attr"`
	Attached string     `xml:"attachedToRef,attr"`
	Attrs    []xml.Attr `xml:",any,attr"`
	Children []bpmnNode `xml:",any"`
}

// loopedActions warns about a service task with a Mozaik action that a sequence flow leads back
// to inside the same process or sub-process. The platform keys each action request by process,
// element, action and execution, and a loop in the same scope keeps the execution: the second
// pass is taken for a replay of the first, so the action does not run again and the process
// waits for good, without an incident. A loop through an embedded sub-process gets a new
// execution each time; an action with iterationVariable gets a new key per counted pass.
func loopedActions(data []byte) []string {
	var root bpmnNode
	if xml.Unmarshal(data, &root) != nil {
		return nil
	}
	var problems []string
	var scope func(container bpmnNode)
	scope = func(container bpmnNode) {
		next := map[string][]string{}
		actions := map[string]bool{}
		for _, child := range container.Children {
			switch child.XMLName.Local {
			case "process", "subProcess", "transaction":
				scope(child)
			}
			if child.XMLName.Local == "sequenceFlow" {
				next[child.Source] = append(next[child.Source], child.Target)
			}
			if child.Attached != "" {
				next[child.Attached] = append(next[child.Attached], child.ID)
			}
			if child.XMLName.Local == "serviceTask" && mozaikAction(child) {
				actions[child.ID] = true
			}
		}
		for id := range actions {
			if reaches(next, id, id) {
				problems = append(problems, "the service task "+id+" is on a loop in the same process or sub-process: "+
					"the second pass is taken for a replay of the first, so its action does not run again and the "+
					"process waits for good; put the repeated steps in an embedded sub-process, or count the passes "+
					"in a variable named by the action's iterationVariable")
			}
		}
	}
	scope(root)
	sort.Strings(problems)
	return problems
}

// mozaikAction reports whether a service task carries a mozaik:action without iterationVariable.
func mozaikAction(task bpmnNode) bool {
	for _, child := range task.Children {
		if child.XMLName.Local == "extensionElements" {
			for _, extension := range child.Children {
				if extension.XMLName.Local == "action" {
					for _, attr := range extension.Attrs {
						if attr.Name.Local == "iterationVariable" && attr.Value != "" {
							return false
						}
					}
					return true
				}
			}
		}
	}
	return false
}

// reaches reports whether a path of flows leads from one element to another.
func reaches(next map[string][]string, from, to string) bool {
	seen := map[string]bool{}
	queue := append([]string(nil), next[from]...)
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if id == to {
			return true
		}
		if !seen[id] {
			seen[id] = true
			queue = append(queue, next[id]...)
		}
	}
	return false
}

// humanTaskAssignments reports CMMN human tasks the tenant refuses: each needs exactly one of a
// flowable:assignee or a single flowable:candidateGroups group, and never flowable:candidateUsers,
// so the task inbox can offer the task and check who may take it.
func humanTaskAssignments(data []byte) []string {
	var root bpmnNode
	if xml.Unmarshal(data, &root) != nil {
		return nil
	}
	var problems []string
	var walk func(node bpmnNode)
	walk = func(node bpmnNode) {
		if node.XMLName.Local == "humanTask" {
			var assignee, group string
			users := false
			for _, attr := range node.Attrs {
				switch attr.Name.Local {
				case "assignee":
					assignee = strings.TrimSpace(attr.Value)
				case "candidateGroups":
					group = strings.TrimSpace(attr.Value)
				case "candidateUsers":
					users = true
				}
			}
			if users || (assignee == "") == (group == "") {
				problems = append(problems, "the human task "+node.ID+" needs exactly one of flowable:assignee "+
					"(one user, e.g. ${actorUserId}) or flowable:candidateGroups (one group key), and no "+
					"flowable:candidateUsers; the tenant refuses it (CMMN human tasks require an explicit user "+
					"assignee or one candidate group)")
			}
		}
		for _, child := range node.Children {
			walk(child)
		}
	}
	walk(root)
	sort.Strings(problems)
	return problems
}

// unmappedDecisions warns about a CMMN decision task without flowable:in or flowable:out
// mappings. The decision sees only the inputs mapped to it, and only mapped outputs reach the
// case: without them it is evaluated with nothing and its result is dropped, and the tenant
// accepts the plan as it is.
func unmappedDecisions(data []byte) []string {
	var root bpmnNode
	if xml.Unmarshal(data, &root) != nil {
		return nil
	}
	var problems []string
	var walk func(node bpmnNode)
	walk = func(node bpmnNode) {
		if node.XMLName.Local == "decisionTask" {
			in, out := 0, 0
			for _, child := range node.Children {
				if child.XMLName.Local == "extensionElements" {
					for _, mapping := range child.Children {
						switch mapping.XMLName.Local {
						case "in":
							in++
						case "out":
							out++
						}
					}
				}
			}
			var missing []string
			if in == 0 {
				missing = append(missing, "flowable:in (the decision's inputs, from case variables)")
			}
			if out == 0 {
				missing = append(missing, "flowable:out (its outputs, back to case variables)")
			}
			if len(missing) > 0 {
				problems = append(problems, "the decision task "+node.ID+" has no "+strings.Join(missing, " and no ")+
					": the decision sees only mapped inputs and only mapped outputs reach the case, e.g. "+
					`<extensionElements><flowable:in source="input.buildingCode" target="buildingCode"/>`+
					`<flowable:out source="managerUserId" target="managerUserId"/></extensionElements>`)
			}
		}
		for _, child := range node.Children {
			walk(child)
		}
	}
	walk(root)
	sort.Strings(problems)
	return problems
}
