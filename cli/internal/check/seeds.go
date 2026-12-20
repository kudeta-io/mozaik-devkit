package check

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"
)

// Entity seeds are applied during activation, after the tenant is paused: a value its entity
// type refuses stops the activation halfway and leaves the tenant in maintenance. The tenant's
// validation does not compare seed values with their type, so the local check does, with the
// rules the tenant applies when it creates the record.

type entityAttribute struct {
	valueType string
	required  bool
	enum      []string
	scale     *int
}

type entityType struct {
	attributes        map[string]entityAttribute
	parent, namespace string
	abstract          bool
}

type seedRef struct {
	file, typeKey, namespace string
	attributes               map[string]any
}

func (r *run) collectEntityType(value any) {
	t, _ := value.(map[string]any)
	key, _ := t["key"].(string)
	if key == "" {
		return
	}
	attributes := map[string]entityAttribute{}
	list, _ := t["attributes"].([]any)
	for _, item := range list {
		a, _ := item.(map[string]any)
		name, _ := a["key"].(string)
		if name == "" {
			continue
		}
		attribute := entityAttribute{}
		attribute.valueType, _ = a["valueType"].(string)
		attribute.required, _ = a["required"].(bool)
		values, _ := a["enumValues"].([]any)
		for _, v := range values {
			attribute.enum = append(attribute.enum, fmt.Sprint(v))
		}
		if s, ok := number(a["decimalScale"]); ok {
			n := int(s)
			attribute.scale = &n
		}
		attributes[name] = attribute
	}
	if r.entityTypes == nil {
		r.entityTypes = map[string]entityType{}
	}
	collected := entityType{attributes: attributes, namespace: r.namespace}
	collected.parent, _ = t["parentEntityTypeKey"].(string)
	collected.abstract, _ = t["abstract"].(bool)
	r.entityTypes[key] = collected
	if r.namespace != "" && !strings.HasPrefix(key, r.namespace+".") {
		r.entityTypes[r.namespace+"."+key] = collected
	}
}

func (r *run) entityType(key, namespace string) (entityType, bool) {
	found, ok := r.entityTypes[key]
	if !ok && namespace != "" {
		found, ok = r.entityTypes[namespace+"."+key]
	}
	return found, ok
}

// entityAttributes adds the attributes of the type's parents. It reports false when a parent is
// not in this package: the attributes are then not all known.
func (r *run) entityAttributes(t entityType) (map[string]entityAttribute, bool) {
	all := map[string]entityAttribute{}
	seen := map[string]bool{}
	for {
		for name, attribute := range t.attributes {
			all[name] = attribute
		}
		if t.parent == "" || seen[t.parent] {
			return all, true
		}
		seen[t.parent] = true
		parent, ok := r.entityType(t.parent, t.namespace)
		if !ok {
			return nil, false
		}
		t = parent
	}
}

func (r *run) collectEntitySeed(file string, value any) {
	s, _ := value.(map[string]any)
	typeKey, _ := s["entityTypeKey"].(string)
	attributes, _ := s["attributes"].(map[string]any)
	r.entitySeeds = append(r.entitySeeds, seedRef{file, typeKey, r.namespace, attributes})
}

var decimalText = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)
var emailText = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// checkEntitySeeds runs once every module was read: a seed may fill a type of another module.
func (r *run) checkEntitySeeds() {
	const stops = "; activation would stop halfway and leave the tenant in maintenance"
	for _, seed := range r.entitySeeds {
		seeded, ok := r.entityType(seed.typeKey, seed.namespace)
		if !ok {
			continue // a type of the tenant or of a module this package does not carry
		}
		if seeded.abstract {
			r.add(seed.file, "/entityTypeKey", "entitySeed", "entity type "+seed.typeKey+" is abstract: name one of its concrete types"+stops)
			continue
		}
		attributes, ok := r.entityAttributes(seeded)
		if !ok {
			continue
		}
		for name, value := range seed.attributes {
			at := "/attributes/" + name
			attribute, known := attributes[name]
			if !known {
				r.add(seed.file, at, "entitySeed", "entity type "+seed.typeKey+" has no attribute "+name+stops)
				continue
			}
			if value == nil {
				continue
			}
			if problem := seedValue(attribute, value); problem != "" {
				r.add(seed.file, at, "entitySeed", problem+stops)
			}
		}
		for name, attribute := range attributes {
			if !attribute.required {
				continue
			}
			if v, present := seed.attributes[name]; !present || v == nil || strings.TrimSpace(fmt.Sprint(v)) == "" {
				r.add(seed.file, "/attributes", "entitySeed", "the required attribute "+name+" of "+seed.typeKey+" is missing"+stops)
			}
		}
	}
}

func seedValue(a entityAttribute, value any) string {
	switch value.(type) {
	case string, bool:
	default:
		if _, ok := number(value); !ok {
			return "a seed attribute value is a string, a number or a boolean"
		}
	}
	text := strings.TrimSpace(fmt.Sprint(value))
	if _, ok := number(value); ok {
		text = numberText(value)
	}
	switch a.valueType {
	case "DECIMAL":
		s, isString := value.(string)
		if !isString {
			return fmt.Sprintf("a DECIMAL value is written as a string, such as \"%s\", not as a JSON number", text)
		}
		if !decimalText.MatchString(s) {
			return "a DECIMAL value is digits with an optional point, such as \"82.5\""
		}
		if a.scale != nil {
			parts := strings.SplitN(strings.TrimRight(s, "0"), ".", 2)
			if strings.Contains(s, ".") && len(parts) == 2 && len(parts[1]) > *a.scale {
				return fmt.Sprintf("the value has more than %d decimal place(s) (decimalScale)", *a.scale)
			}
		}
	case "NUMBER":
		if _, ok := new(big.Float).SetString(text); !ok {
			return "a NUMBER value must be a number"
		}
	case "BOOLEAN":
		if _, ok := value.(bool); !ok && !strings.EqualFold(text, "true") && !strings.EqualFold(text, "false") {
			return "a BOOLEAN value is true or false"
		}
	case "DATE":
		if _, err := time.Parse("2006-01-02", text); err != nil {
			return "a DATE value is written as YYYY-MM-DD"
		}
	case "EMAIL":
		if text != "" && !emailText.MatchString(text) {
			return "an EMAIL value must be an e-mail address"
		}
	}
	if len(a.enum) > 0 && text != "" {
		for _, allowed := range a.enum {
			if allowed == text {
				return ""
			}
		}
		return "the value is not one of the attribute's enumValues (" + strings.Join(a.enum, ", ") + ")"
	}
	return ""
}

// number reads a JSON number as the schema decoder gives it.
func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case interface{ Float64() (float64, error) }:
		f, err := n.Float64()
		return f, err == nil
	case fmt.Stringer:
		if f, ok := new(big.Float).SetString(n.String()); ok {
			v, _ := f.Float64()
			return v, true
		}
	}
	return 0, false
}

func numberText(v any) string {
	if s, ok := v.(fmt.Stringer); ok {
		return s.String()
	}
	return fmt.Sprint(v)
}
