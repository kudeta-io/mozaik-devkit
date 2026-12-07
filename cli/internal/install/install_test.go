package install

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/testkit"
)

func read(t *testing.T, p string) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeZip(t *testing.T, p string, files map[string]string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for name, body := range files {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	z.Close()
	f.Close()
}

func bundle(key, skill, policy string) map[string][]byte {
	return map[string][]byte{
		"contracts.json":                                       []byte(`{"contentSha256":"` + key + `","kit":{"version":"` + key[:4] + `"}}`),
		"authoring/skills/mozaik/SKILL.md":                     []byte(skill),
		"authoring/skills/mozaik-document-generation/SKILL.md": []byte(policy),
	}
}

func TestRefreshPreservesTenantFilesAndRefusesEditedManagedSkills(t *testing.T) {
	policy := "Read [the policy]({{KIT}}/docs/concepts/document-generations.md) first."
	root := filepath.Join(t.TempDir(), "workspace")
	os.MkdirAll(root, 0o755)
	os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("Tenant instruction: retain approval."), 0o644)
	os.WriteFile(filepath.Join(root, "business.json"), []byte(`{"name":"retained"}`), 0o644)
	a, b := testkit.Hex('a'), testkit.Hex('b')
	for _, step := range []struct{ key, body string }{{a, "first {{KIT}}"}, {b, "second {{KIT}}"}} {
		if _, err := Install(bundle(step.key, step.body, policy), root, "connected-web-opencode", nil); err != nil {
			t.Fatal(err)
		}
	}
	real, _ := filepath.EvalSymlinks(root)
	if got := read(t, filepath.Join(root, ".agents/skills/mozaik-document-generation/SKILL.md")); got != strings.ReplaceAll(policy, "{{KIT}}", filepath.Join(real, ".mozaik-authoring", b)+"/authoring") {
		t.Fatal("the policy skill links the installed kit")
	}
	if read(t, filepath.Join(root, "business.json")) != `{"name":"retained"}` {
		t.Fatal("tenant file changed")
	}
	agents := read(t, filepath.Join(root, "AGENTS.md"))
	if strings.Count(agents, "Tenant instruction: retain approval.") != 1 || strings.Count(agents, "<!-- mozaik-connected-authoring:start -->") != 1 {
		t.Fatal(agents)
	}
	skill := filepath.Join(root, ".agents/skills/mozaik/SKILL.md")
	if !strings.HasPrefix(read(t, skill), "second ") {
		t.Fatal("skill not refreshed")
	}
	os.WriteFile(skill, []byte("human change"), 0o644)
	if _, err := Install(bundle(testkit.Hex('c'), "third", policy), root, "connected-web-opencode", nil); err == nil || !strings.Contains(err.Error(), "edited") {
		t.Fatalf("must not overwrite a human-edited skill: %v", err)
	}
	if read(t, skill) != "human change" {
		t.Fatal("edited skill overwritten")
	}
	var current map[string]any
	json.Unmarshal([]byte(read(t, filepath.Join(root, ".mozaik-authoring/current.json"))), &current)
	if current["contentSha256"] != b {
		t.Fatal(current)
	}
	os.Remove(skill)
	outside := filepath.Join(filepath.Dir(root), "outside")
	os.WriteFile(outside, []byte("untouched"), 0o644)
	os.Symlink(outside, skill)
	if _, err := Install(bundle(testkit.Hex('d'), "fourth", policy), root, "connected-web-opencode", nil); err == nil {
		t.Fatal("must reject a managed symlink")
	}
	if read(t, outside) != "untouched" {
		t.Fatal("wrote through a symlink")
	}
}

func TestClaudeCodeLinksTheKitRelativelyAndKeepsTheUsersFilesAndServers(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "CLAUDE.md"), []byte("Team rule: no Friday activations."), 0o644)
	os.WriteFile(filepath.Join(root, ".mcp.json"), []byte(`{"mcpServers":{"other":{"type":"stdio","command":"x"}},"z":1}`), 0o644)
	e := testkit.Hex('e')
	files := map[string][]byte{
		"contracts.json":                   []byte(`{"contentSha256":"` + e + `","kit":{"version":"1"}}`),
		"authoring/skills/mozaik/SKILL.md": []byte("read {{KIT}}/guides/a.md"),
		"schema/x.json":                    []byte("{}"),
	}
	server := &MCPServer{URL: "https://api.example/api/v1/admin/authoring/mcp", Tenant: "349b6781-b78e-4a89-8dd3-8876a7b0ed24"}
	for range 2 {
		if _, err := Install(files, root, "claude-code", server); err != nil {
			t.Fatal(err)
		}
	}
	if got := read(t, filepath.Join(root, ".claude/skills/mozaik/SKILL.md")); got != "read .mozaik-authoring/"+e+"/authoring/guides/a.md" {
		t.Fatal(got)
	}
	if _, err := os.Stat(filepath.Join(root, ".agents")); err == nil {
		t.Fatal("no .agents for Claude Code")
	}
	text := read(t, filepath.Join(root, "CLAUDE.md"))
	if !strings.HasPrefix(text, "Team rule: no Friday activations.") || strings.Count(text, "mozaik-claude-code-authoring:start") != 1 || strings.Contains(text, root) {
		t.Fatal(text)
	}
	mcp := read(t, filepath.Join(root, ".mcp.json"))
	if !strings.Contains(mcp, `"other": {`) || strings.Index(mcp, `"mcpServers"`) > strings.Index(mcp, `"z"`) {
		t.Fatal("the user's servers and key order are kept:\n" + mcp)
	}
	var parsed struct{ MCPServers map[string]any }
	json.Unmarshal([]byte(mcp), &parsed)
	got, _ := json.Marshal(parsed.MCPServers["mozaik"])
	want := `{"headers":{"X-Tenant-Id":"349b6781-b78e-4a89-8dd3-8876a7b0ed24"},"oauth":{"callbackPort":39177,"clientId":"mozaik-authoring"},"type":"http","url":"https://api.example/api/v1/admin/authoring/mcp"}`
	if string(got) != want {
		t.Fatal(string(got))
	}
}

func TestDocumentationBesideTheContractsGetsItsOwnKitDirectory(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "workspace")
	os.MkdirAll(root, 0o755)
	jar := filepath.Join(base, "validator/lib/mozaik-configuration-schema.jar")
	writeZip(t, jar, map[string]string{"contracts.json": `{"contentSha256":"` + testkit.Hex('a') + `","kit":{"version":"1"}}`,
		"schema/x.json": "{}", "authoring/skills/mozaik/SKILL.md": "stale"})
	docs := func(key, body string) {
		writeZip(t, filepath.Join(base, "validator/authoring.zip"), map[string]string{"authoring.json": `{"contentSha256":"` + key + `"}`,
			"authoring/skills/mozaik/SKILL.md": body + " {{KIT}}", "authoring/guides/g.md": body})
	}
	var directories []string
	for _, step := range []struct {
		key  string
		body string
	}{{testkit.Hex('1'), "first"}, {testkit.Hex('2'), "second"}} {
		docs(step.key, step.body)
		files, err := FromBundles(jar, "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Install(files, root, "connected-web-opencode", nil); err != nil {
			t.Fatal(err)
		}
		var current struct{ Directory, AuthoringSha256 string }
		json.Unmarshal([]byte(read(t, filepath.Join(root, ".mozaik-authoring/current.json"))), &current)
		if current.AuthoringSha256 != step.key || current.Directory != testkit.Hex('a')+"-"+step.key[:16] {
			t.Fatalf("%+v", current)
		}
		directories = append(directories, current.Directory)
		if got := read(t, filepath.Join(root, ".mozaik-authoring", current.Directory, "authoring/guides/g.md")); got != step.body {
			t.Fatal(got)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".mozaik-authoring", directories[0])); err != nil {
		t.Fatal("the previous kit stays")
	}
	if strings.Contains(read(t, filepath.Join(root, ".agents/skills/mozaik/SKILL.md")), "stale") {
		t.Fatal("documentation comes from authoring.zip")
	}
}

func TestRefreshRemovesSkillsTheNewKitNoLongerShips(t *testing.T) {
	root := filepath.Join(t.TempDir(), "workspace")
	os.MkdirAll(root, 0o755)
	a, b, c := testkit.Hex('a'), testkit.Hex('b'), testkit.Hex('c')
	if _, err := Install(bundle(a, "first {{KIT}}", "retired {{KIT}}"), root, "claude-code", nil); err != nil {
		t.Fatal(err)
	}
	retired := filepath.Join(root, ".claude/skills/mozaik-document-generation/SKILL.md")
	if _, err := os.Stat(retired); err != nil {
		t.Fatal("second skill not installed")
	}
	only := func(key string) map[string][]byte {
		files := bundle(key, "next {{KIT}}", "")
		delete(files, "authoring/skills/mozaik-document-generation/SKILL.md")
		return files
	}
	if _, err := Install(only(b), root, "claude-code", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(retired)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a skill the kit no longer ships stays installed")
	}
	if !strings.HasPrefix(read(t, filepath.Join(root, ".claude/skills/mozaik/SKILL.md")), "next ") {
		t.Fatal("skill not refreshed")
	}
	// An edited retired skill is a person's work: the refresh stops instead of deleting it.
	if _, err := Install(bundle(c, "first {{KIT}}", "retired {{KIT}}"), root, "claude-code", nil); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(retired, []byte("human change"), 0o644)
	if _, err := Install(only(testkit.Hex('d')), root, "claude-code", nil); err == nil || !strings.Contains(err.Error(), "edited") {
		t.Fatalf("must not delete an edited retired skill: %v", err)
	}
	if read(t, retired) != "human change" {
		t.Fatal("edited retired skill removed")
	}
}
