// Package tests checks the devkit's guidance: skills link existing guides, and the review
// scenarios cover what they must.
package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
)

func root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(file))
}

// Skills link the kit as {{KIT}}/... when installed, relatively in the exported plugin.
var link = regexp.MustCompile(`\]\((?:\{\{KIT\}\}|\.\./\.\.)/([^)#]+)(?:#[^)]*)?\)`)

func TestSkillLinksResolveInTheInstalledKit(t *testing.T) {
	skills, _ := filepath.Glob(filepath.Join(root(), "skills/*/SKILL.md"))
	if len(skills) == 0 {
		t.Fatal("no skills")
	}
	for _, skill := range skills {
		data, _ := os.ReadFile(skill)
		for _, m := range link.FindAllStringSubmatch(string(data), -1) {
			if _, err := os.Stat(filepath.Join(root(), m[1])); err != nil {
				t.Errorf("%s: %s", filepath.Base(filepath.Dir(skill)), m[1])
			}
		}
	}
}

func TestReviewScenariosCoverDependenciesEvolutionAndAuthority(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(root(), "evaluations/authoring-scenarios.json"))
	if err != nil {
		t.Fatal(err)
	}
	var suite struct {
		Criteria  []string
		Scenarios []struct {
			ID       string
			Request  string
			Expected any
			Criteria []string
		}
	}
	if err := json.Unmarshal(data, &suite); err != nil {
		t.Fatal(err)
	}
	criteria := map[string]bool{}
	for _, c := range suite.Criteria {
		criteria[c] = true
	}
	ids := map[string]bool{}
	for _, s := range suite.Scenarios {
		if ids[s.ID] {
			t.Errorf("duplicate scenario %s", s.ID)
		}
		ids[s.ID] = true
		if s.Request == "" || s.Expected == nil {
			t.Errorf("%s needs a request and an expectation", s.ID)
		}
		for _, c := range s.Criteria {
			if !criteria[c] {
				t.Errorf("%s: unknown criterion %s", s.ID, c)
			}
		}
	}
	for _, required := range []string{"existing-module", "missing-action", "missing-provider", "version-mismatch",
		"human-approval", "unavailable-tool", "uncertain-write"} {
		if !ids[required] {
			t.Errorf("missing scenario %s", required)
		}
	}
}
