package check

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Structural rules of the tenant's package validation that the definition schemas do not express,
// mirrored with the tenant's codes (as Keyword) so `mozaik validate --local` refuses what the tenant
// refuses. The BPMN subset (bpmn.unsupported, bpmn.schema.invalid) is not mirrored: it needs the
// tenant's process policy, its condition grammar and Flowable's BPMN 2.0 schema validation.

// tenantRules checks one definition as the tenant does, and collects what the package-wide
// rules (checkTenantRules) need.
func (r *run) tenantRules(key, collection, file string, value any) {
	v, _ := value.(map[string]any)
	if v == nil {
		return
	}
	switch {
	case key == "lists" && v["mode"] == "JDBC_QUERY":
		// ListProviderValidation: the list runtime serves STATIC and HTTP_QUERY only.
		r.add(file, "/mode", "lists.jdbc.unsupported", fmt.Sprintf("list %v uses mode JDBC_QUERY, which the runtime does not serve yet: reading it would fail. Use STATIC items or an HTTP_QUERY provider", v["id"]))
	case key == "taskDefinitions":
		r.taskDefinitions = append(r.taskDefinitions, definitionRef{file, v})
		if _, ok := v["workflowBindings"]; ok {
			// TaskWorkflowBindingsValidation: stored and never read.
			r.add(file, "/workflowBindings", "taskDefinitions.workflowBindings.unsupported", fmt.Sprintf("task definition %v has workflowBindings, which nothing reads. Bind a BPMN user task on its BPMN definition (bindings.userTasks) instead", v["key"]))
		}
		if sla, ok := v["sla"].(map[string]any); ok {
			r.slaTemplates(file, sla)
		}
		outcomes, _ := member(v, "completion", "outcomes").([]any)
		for j, item := range outcomes {
			if outcome, _ := item.(map[string]any); outcome != nil {
				if _, ok := outcome["resolutionOutcome"]; ok {
					r.add(file, fmt.Sprintf("/completion/outcomes/%d/resolutionOutcome", j), "taskDefinition.outcome.resolutionOutcome.misplaced", fmt.Sprintf("task definition %v: resolutionOutcome is read from the outcome's variables only; move it to variables.resolutionOutcome", v["key"]))
				}
			}
		}
	case key == "intakeProfiles":
		pipeline, ok := v["ingestionPipeline"].(map[string]any)
		if !ok {
			pipeline, _ = v["standardWorkflow"].(map[string]any)
		}
		if routing, ok := pipeline["routing"].(map[string]any); ok {
			if r.routed == nil {
				r.routed, r.fallbacks = map[string]bool{}, map[string]bool{}
			}
			allowed, _ := routing["allowedTaskDefinitionKeys"].([]any)
			for _, k := range allowed {
				r.routed[fmt.Sprint(k)] = true
			}
			if fallback, _ := routing["fallbackTaskDefinitionKey"].(string); strings.TrimSpace(fallback) != "" {
				r.routed[fallback], r.fallbacks[fallback] = true, true
			}
		}
	case key == "secrets":
		// SecretProvisioningValidation: a package only declares a secret.
		provisioning, _ := v["valueProvisioning"].(map[string]any)
		if strategy, ok := provisioning["strategy"]; ok && strategy != nil && strategy != "PLACEHOLDER" && strategy != "MANUAL" {
			r.add(file, "/valueProvisioning/strategy", "secrets.valueProvisioning.strategy.unsupported", fmt.Sprintf("unsupported valueProvisioning.strategy %v: only PLACEHOLDER and MANUAL are supported; a package declares the secret and its value is set on the tenant (mozaik secret set)", strategy))
		}
	case key == "sources" && collection == "connections":
		r.connectionKey(v)
	case key == "integrations":
		// IntegrationCompletenessValidation: activation skips an item that lacks a field it needs.
		switch collection {
		case "connections":
			r.connectionKey(v)
			r.require(file, v, "key", "name", "providerType", "baseUrl")
		case "inboundApis":
			r.require(file, v, "key", "name", "url/method", "url/path")
		case "outboundApis":
			r.require(file, v, "key", "name", "connectionKey")
			if k := scalar(v["connectionKey"]); k != "" {
				r.outbound = append(r.outbound, outboundRef{file, k, scalar(v["key"])})
			}
		case "workflowBindings":
			r.require(file, v, "processKey")
			bindings, _ := v["bindings"].([]any)
			if len(bindings) == 0 {
				r.incomplete(file, "bindings")
			}
			for i, item := range bindings {
				binding, _ := item.(map[string]any)
				r.requireAt(file, fmt.Sprintf("/bindings/%d", i), binding, "bpmnElementId", "outboundApiKey")
			}
		}
	}
}

// slaTaskFields are the ${task.<field>} names an SLA workflow action renders, as
// TaskSlaTemplateValidation.TASK_FIELDS (TestSlaTaskFieldsMatchTheTenant keeps them in sync).
var slaTaskFields = []string{"businessKey", "id", "objectId", "objectType", "slaStatus", "taskDefinitionKey",
	"taskKey", "title", "workflowProcessInstanceId", "workflowProcessKey", "workflowTaskId", "workflowTaskKey"}

// slaPlaceholder is TaskSlaTemplateValidation.PLACEHOLDER; the class is Java's \s.
var slaPlaceholder = regexp.MustCompile(`\$\{[ \t\n\x0B\f\r]*task\.([A-Za-z]+)[ \t\n\x0B\f\r]*}`)

// slaTemplates mirrors TaskSlaTemplateValidation: in a task SLA, only a workflow action's
// processKey, bpmnElementId, workflowTaskKey, businessKey, idempotencyKey and top-level input
// strings are templates, and they render only ${task.<field>} of slaTaskFields.
func (r *run) slaTemplates(file string, sla map[string]any) {
	templates := map[string]bool{}
	actions, _ := sla["actions"].([]any)
	for i, item := range actions {
		action, _ := item.(map[string]any)
		switch strings.ToUpper(javaText(action["type"])) {
		case "WORKFLOW_ACTION", "WORKFLOW_ESCALATION", "EMIT_WORKFLOW_ESCALATION":
		default:
			continue
		}
		for _, field := range []string{"processKey", "bpmnElementId", "workflowTaskKey", "businessKey", "idempotencyKey"} {
			templates[fmt.Sprintf("/actions/%d/%s", i, field)] = true
		}
		input, _ := action["input"].(map[string]any)
		for key := range input {
			templates[fmt.Sprintf("/actions/%d/input/%s", i, key)] = true
		}
	}
	r.slaVisit(file, sla, "", templates)
}

func (r *run) slaVisit(file string, node any, pointer string, templates map[string]bool) {
	switch v := node.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			r.slaVisit(file, v[key], pointer+"/"+key, templates)
		}
	case []any:
		for i, item := range v {
			r.slaVisit(file, item, fmt.Sprintf("%s/%d", pointer, i), templates)
		}
	case string:
		if !strings.Contains(v, "${") {
			return
		}
		field := "sla" + strings.ReplaceAll(pointer, "/", ".")
		if !templates[pointer] {
			r.add(file, "/sla"+pointer, "taskDefinitions.sla.template.unsupported", field+
				" has ${...}, which is not a template here and would be used literally. Only a workflow action's"+
				" processKey, bpmnElementId, businessKey, idempotencyKey and input values render ${task.<field>}.")
			return
		}
		known := true
		for _, match := range slaPlaceholder.FindAllStringSubmatch(v, -1) {
			known = known && slices.Contains(slaTaskFields, match[1])
		}
		if !known || strings.Contains(slaPlaceholder.ReplaceAllString(v, ""), "${") {
			r.add(file, "/sla"+pointer, "taskDefinitions.sla.template.unknown", field+
				" uses a placeholder that is not rendered. Only ${task.<field>} renders, with <field> one of "+
				strings.Join(slaTaskFields, ", ")+".")
		}
	}
}

// javaText is Jackson's asText(""): a scalar's text, "" for a missing value, object or array.
func javaText(value any) string {
	switch value.(type) {
	case nil, map[string]any, []any:
		return ""
	}
	return fmt.Sprint(value)
}

type definitionRef struct {
	file  string
	value map[string]any
}

type outboundRef struct{ file, connection, key string }

// checkTenantRules runs the rules that need the whole package.
func (r *run) checkTenantRules() {
	for _, api := range r.outbound {
		if !r.connectionKeys[api.connection] {
			r.add(api.file, "/connectionKey", "integrations.item.connection.unknown", fmt.Sprintf("outbound API %s names connection %s, which no integration or source connection of the package declares; activation would skip the API", api.key, api.connection))
		}
	}
	// DocumentRoutingReviewValidation: routing creates a review with a fallback template, or an
	// allowed one that declares a resolution, and resolves it by RETRY or REJECT.
	for _, task := range r.taskDefinitions {
		key := scalar(task.value["key"])
		outcomes, _ := member(task.value, "completion", "outcomes").([]any)
		declares := false
		for _, item := range outcomes {
			if variables, _ := member(item, "variables").(map[string]any); variables != nil {
				_, has := variables["resolutionOutcome"]
				declares = declares || has
			}
		}
		if !r.routed[key] || !(r.fallbacks[key] || declares) {
			continue
		}
		retry, reject := false, false
		for j, item := range outcomes {
			resolution := scalar(member(item, "variables", "resolutionOutcome"))
			if resolution != "RETRY" && resolution != "REJECT" {
				not := ""
				if resolution != "" {
					not = ", not " + resolution
				}
				r.add(task.file, fmt.Sprintf("/completion/outcomes/%d/variables/resolutionOutcome", j), "routing.review.outcome.unsupported", "review template "+key+": every outcome needs variables.resolutionOutcome RETRY or REJECT"+not+"; routing creates a review with this template and fails otherwise")
			}
			retry = retry || resolution == "RETRY"
			reject = reject || resolution == "REJECT"
		}
		if !retry || !reject {
			r.add(task.file, "/completion/outcomes", "routing.review.outcomes.incomplete", "review template "+key+" needs a RETRY and a REJECT outcome (variables.resolutionOutcome)")
		}
	}
}

func (r *run) connectionKey(v map[string]any) {
	if k := scalar(v["key"]); k != "" {
		if r.connectionKeys == nil {
			r.connectionKeys = map[string]bool{}
		}
		r.connectionKeys[k] = true
	}
}

func (r *run) require(file string, v map[string]any, fields ...string) {
	r.requireAt(file, "", v, fields...)
}

// requireAt reports each field (a slash path below at) that is missing or blank, unless the schema
// already reported it as a missing property.
func (r *run) requireAt(file, at string, v map[string]any, fields ...string) {
	for _, field := range fields {
		if scalar(member(v, strings.Split(field, "/")...)) != "" {
			continue
		}
		parent, name := at, field
		if i := strings.LastIndex(field, "/"); i >= 0 {
			parent, name = at+"/"+field[:i], field[i+1:]
		}
		if parent == "" {
			parent = "/"
		}
		if r.schemaMissing(file, parent, name) {
			continue
		}
		r.incomplete(file, strings.TrimPrefix(at+"/"+field, "/"))
	}
}

func (r *run) incomplete(file, field string) {
	r.add(file, "/"+field, "integrations.item.incomplete", "integration item has no "+strings.ReplaceAll(field, "/", ".")+": activation would skip it, so it would not exist on the tenant")
}

func (r *run) schemaMissing(file, parent, name string) bool {
	for _, issue := range r.issues {
		if issue.File == r.name(file) && issue.Path == parent && issue.Keyword == "required" &&
			issue.Message == fmt.Sprintf("missing property %q", name) {
			return true
		}
	}
	return false
}

// member walks objects by member names; nil when a step is missing.
func member(value any, names ...string) any {
	for _, name := range names {
		object, _ := value.(map[string]any)
		if object == nil {
			return nil
		}
		value = object[name]
	}
	return value
}

// scalar is a string, number or boolean as trimmed text ("" for anything else), as the tenant
// reads a field's text.
func scalar(value any) string {
	switch value.(type) {
	case nil, map[string]any, []any:
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
