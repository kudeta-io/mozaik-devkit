package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/kit"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/testkit"
)

type recorder struct {
	validated int
	archive   []byte
	result    tenant.Validation
	review    tenant.Review
	activated int
	active    string
	seeded    []bool
}

func (r *recorder) Seed(_ string, dryRun bool) (tenant.SeedResult, error) {
	r.seeded = append(r.seeded, dryRun)
	created := []tenant.SeedEntry{{Kind: "unit", Key: "finance"}}
	if dryRun {
		created = append(created, tenant.SeedEntry{Kind: "relation", Key: "it MEMBER_OF network"})
	}
	raw, _ := json.Marshal(map[string]any{"dryRun": dryRun, "created": created})
	return tenant.SeedResult{DryRun: dryRun, Created: created, Raw: raw}, nil
}

func (r *recorder) Configurations() ([]tenant.Entry, error) { return nil, nil }
func (r *recorder) Validate(archive []byte) (tenant.Validation, error) {
	r.validated++
	r.archive = archive
	return r.result, nil
}
func (r *recorder) Export([]byte) ([]byte, string, *tenant.Validation, error) {
	return nil, "", nil, nil
}
func (r *recorder) Push(string, json.Number, []byte) (tenant.Entry, error) {
	return tenant.Entry{}, nil
}
func (r *recorder) Create([]byte) (tenant.Entry, error)  { return tenant.Entry{}, nil }
func (r *recorder) Download(string) ([]byte, error)      { return nil, nil }
func (r *recorder) Review(string) (tenant.Review, error) { return r.review, nil }
func (r *recorder) Snapshot(id string) (tenant.Entry, error) {
	return tenant.Entry{Configuration: r.review.Snapshot.Configuration, ActiveConfigurationID: r.active}, nil
}
func (r *recorder) Operations(string) ([]tenant.Operation, error) { return nil, nil }
func (r *recorder) Operation(string, string) (tenant.Operation, error) {
	return tenant.Operation{}, nil
}
func (r *recorder) StartOperation(id, _, kind string, _ tenant.Proof) (tenant.Operation, error) {
	result := `{}`
	switch kind {
	case "PREPARE_RUNTIME":
		result = `{"publicationReady":true}`
	case "PUBLISH":
		r.activated++
		r.active = id
		result = `{"followUpState":"SUCCEEDED"}`
	}
	return tenant.Operation{ID: kind, Kind: kind, State: "SUCCEEDED", Result: json.RawMessage(result)}, nil
}

func harness(t *testing.T) (app, *bytes.Buffer, *bytes.Buffer, *recorder) {
	k := testkit.Kit(t)
	var out, errs bytes.Buffer
	r := &recorder{result: tenant.Validation{Valid: true}}
	return app{out: &out, err: &errs, kit: func() (*kit.Kit, error) { return k, nil },
		tenant: func(string, string) tenant.Activator { return r }}, &out, &errs, r
}

func in(t *testing.T, dir string) {
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
}

func TestVersionIsThePlatformReleaseWhenOneIsBuiltIn(t *testing.T) {
	a, out, _, _ := harness(t)
	if err := a.run([]string{"--version"}); err != nil || out.String() != "mozaik "+version()+"\n" {
		t.Fatalf("devkit build: %q %v", out.String(), err)
	}
	releaseVersion = "1.4.0-main.42"
	t.Cleanup(func() { releaseVersion = "" })
	out.Reset()
	if err := a.run([]string{"--version"}); err != nil || out.String() != "mozaik 1.4.0-main.42\n" {
		t.Fatalf("platform build: %q %v", out.String(), err)
	}
}

func TestInitAndNamedConfigurations(t *testing.T) {
	a, _, _, _ := harness(t)
	project := filepath.Join(t.TempDir(), "example")
	if err := a.run([]string{"init", project}); err != nil {
		t.Fatal(err)
	}
	if err := a.run([]string{"--config", "second", "init", project, "--add"}); err != nil {
		t.Fatal(err)
	}
	in(t, project)
	first, err := a.loadProject("")
	if err != nil {
		t.Fatal(err)
	}
	second, _ := a.loadProject("second")
	if first.name != "default" || first.pkg == second.pkg {
		t.Fatal(first, second)
	}
	data, _ := os.ReadFile("mozaik.json")
	if strings.Contains(string(data), "hooks") {
		t.Fatal("no hooks are written")
	}
	if _, err := os.Stat(".mozaik/schemas/tenant-configuration-package.schema.json"); err != nil {
		t.Fatal(err)
	}
	if err := a.run([]string{"init", project}); err == nil || !strings.Contains(err.Error(), "not empty") {
		t.Fatal(err)
	}
	if _, err := a.loadProject("absent"); err == nil || !strings.Contains(err.Error(), "unknown configuration") {
		t.Fatal(err)
	}
	// Schemas follow the kit: stale ones go, new ones come.
	os.WriteFile(".mozaik/schemas/stale.schema.json", []byte("{}"), 0o644)
	k, _ := a.kit()
	if err := a.syncSchemas(project, k); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(".mozaik/schemas/stale.schema.json"); err == nil {
		t.Fatal("stale schema kept")
	}
}

func TestKitInstallWritesClaudeCodeSkillsAndTheMCPServer(t *testing.T) {
	a, out, _, _ := harness(t)
	project := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", project})
	in(t, project)
	tenantID := "349B6781-B78E-4A89-8DD3-8876A7B0ED24"
	if err := a.run([]string{"kit", "install", "--api-url", "https://api.example.test/api/v1/", "--tenant", tenantID}); err != nil {
		t.Fatal(err)
	}
	skill, _ := os.ReadFile(".claude/skills/mozaik/SKILL.md")
	if !regexp.MustCompile(`\.mozaik-authoring/[a-f0-9]{64}-[a-f0-9]{16}/authoring/docs/`).Match(skill) || bytes.Contains(skill, []byte("{{KIT}}")) {
		t.Fatal(string(skill))
	}
	// Every link of the installed skill resolves in the project.
	for _, m := range regexp.MustCompile(`\]\(([^)#]+)`).FindAllStringSubmatch(string(skill), -1) {
		if _, err := os.Stat(m[1]); err != nil {
			t.Error("broken link " + m[1])
		}
	}
	claude, _ := os.ReadFile("CLAUDE.md")
	if !bytes.Contains(claude, []byte("claude-code-admin-mcp")) {
		t.Fatal(string(claude))
	}
	var mcp struct {
		MCPServers map[string]struct {
			URL     string
			Headers map[string]string
			OAuth   struct{ ClientID string } `json:"oauth"`
		} `json:"mcpServers"`
	}
	data, _ := os.ReadFile(".mcp.json")
	json.Unmarshal(data, &mcp)
	server := mcp.MCPServers["mozaik"]
	if server.URL != "https://api.example.test/api/v1/admin/authoring/mcp" || server.Headers["X-Tenant-Id"] != strings.ToLower(tenantID) ||
		server.OAuth.ClientID != "mozaik-authoring" {
		t.Fatal(string(data))
	}
	project2, _ := a.loadProject("")
	if project2.config.Object("tenant").String("apiUrl") != "https://api.example.test/api/v1" {
		t.Fatal("the tenant is remembered")
	}
	if !strings.Contains(out.String(), "Installed authoring kit") {
		t.Fatal(out.String())
	}
	if err := a.run([]string{"kit", "install", "--api-url", "http://api.example.test/api/v1", "--tenant", tenantID}); err == nil {
		t.Fatal("http accepted")
	}
}

func TestKitInstallNamesATenantByItsKey(t *testing.T) {
	a, _, _, _ := harness(t)
	project := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", project})
	in(t, project)
	if err := a.run([]string{"kit", "install", "--api-url", "https://api.example.test/api/v1", "--tenant", "devkit-trial"}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(".mcp.json")
	if !bytes.Contains(data, []byte(`"X-Tenant-Id": "devkit-trial"`)) {
		t.Fatal(string(data))
	}
	for _, bad := range []string{"-leading", "with space", "a/../b", "UPPER"} {
		if err := a.run([]string{"kit", "install", "--api-url", "https://api.example.test/api/v1", "--tenant", bad}); err == nil {
			t.Fatal(bad + " accepted")
		}
	}
}

func TestProjectPathsCannotEscape(t *testing.T) {
	root := t.TempDir()
	for _, p := range []string{"../outside", "/etc/passwd"} {
		if _, err := within(root, p); err == nil || !strings.Contains(err.Error(), "inside") {
			t.Fatal(p, err)
		}
	}
}

func TestValidateChecksLocallyAndAsksTheTenantOnlyWhenConnected(t *testing.T) {
	a, out, _, r := harness(t)
	project := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", project})
	testkit.Copy(t, filepath.Join(testkit.Devkit(), "examples/scheduled-maintenance-package"), filepath.Join(project, "configurations/default"))
	in(t, project)
	if err := a.run([]string{"validate"}); err != nil || r.validated != 0 || !strings.Contains(out.String(), "Not validated by a tenant") {
		t.Fatal(err, r.validated, out.String())
	}
	p, _ := a.loadProject("")
	p.rememberTenant("https://api.example.test/api/v1", "349b6781-b78e-4a89-8dd3-8876a7b0ed24", "")
	if err := a.run([]string{"validate"}); err != nil || r.validated != 1 || !strings.Contains(out.String(), "Valid on the tenant") {
		t.Fatal(err, r.validated)
	}
	if err := a.run([]string{"validate", "--local"}); err != nil || r.validated != 1 {
		t.Fatal(err, r.validated)
	}
	if err := a.run([]string{"validate", "--server"}); err != nil || r.validated != 2 {
		t.Fatal("--server is still accepted", err)
	}
	r.result = tenant.Validation{Valid: false, Issues: []tenant.Issue{{Severity: "error", Code: "X", Path: "/a", Message: "bad"}}}
	if err := a.run([]string{"validate"}); err == nil || !strings.Contains(out.String(), "error: X /a bad") {
		t.Fatal(err, out.String())
	}
	os.WriteFile("configurations/default/package-manifest.json", []byte("{}"), 0o644)
	if err := a.run([]string{"validate"}); err == nil || !strings.Contains(err.Error(), "local check found") || r.validated != 3 {
		t.Fatal("the tenant is not asked when the local check fails", err, r.validated)
	}
}

func TestCommandsWithoutArgumentsRefuseAPathInsteadOfIgnoringIt(t *testing.T) {
	a, out, _, r := harness(t)
	project := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", project})
	testkit.Copy(t, filepath.Join(testkit.Devkit(), "examples/scheduled-maintenance-package"), filepath.Join(project, "configurations/default"))
	in(t, project)
	for _, c := range []struct {
		args []string
		says string
	}{
		{[]string{"validate", "--local", "some/other/package"}, "validate takes no path"},
		{[]string{"validate", "some/other/package", "--local"}, "--config NAME validate"},
		{[]string{"status", "extra"}, "status takes no arguments"},
		{[]string{"push", "extra"}, "push takes no arguments"},
		{[]string{"tenant", "login", "acme"}, "name the tenant with --tenant"},
		{[]string{"kit", "install", "elsewhere"}, "kit install takes no arguments"},
	} {
		err := a.run(c.args)
		var usage usageError
		if !errors.As(err, &usage) || !strings.Contains(err.Error(), c.says) {
			t.Fatal(c.args, err)
		}
	}
	if r.validated != 0 || strings.Contains(out.String(), "passed") {
		t.Fatal("a refused command checked nothing", r.validated, out.String())
	}
	if err := a.run([]string{"validate", "--local"}); err != nil {
		t.Fatal(err)
	}
}

func TestValidateAssemblesModuleSources(t *testing.T) {
	a, out, errs, r := harness(t)
	a.sourceCache = t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	project := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", project})
	in(t, project)
	// The base module moves out of the package; a second module comes from a git repository.
	os.MkdirAll("shared", 0o755)
	if err := os.Rename("configurations/default/modules/base", "shared/base"); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(t.TempDir(), "repo")
	os.MkdirAll(filepath.Join(repo, "modules/crm"), 0o755)
	os.WriteFile(filepath.Join(repo, "modules/crm/manifest.json"), []byte(`{"apiVersion":"mozaik.kudeta.io/tenant-configuration-module/v1",`+
		`"kind":"TenantConfigurationModule","metadata":{"key":"crm","name":"CRM"},"definitionNamespace":"crm",`+
		`"role":"business-capability","definitions":{}}`), 0o644)
	for _, args := range [][]string{{"init", "--quiet"}, {"add", "--all"}, {"commit", "--quiet", "-m", "crm"}, {"tag", "v1.0.0"}} {
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(b))
		}
	}
	manifest := `{"apiVersion":"mozaik.kudeta.io/tenant-configuration-package/v2","kind":"TenantConfigurationPackage",` +
		`"metadata":{"key":"example","version":"1.0.0","name":"example"},"modules":[` +
		`{"namespace":"base","key":"base","source":{"path":"../../shared/base"}},` +
		`{"namespace":"crm","key":"crm","source":{"git":` + strconv.Quote(repo) + `,"ref":"v1.0.0","dir":"modules/crm"}}]}`
	os.WriteFile("configurations/default/package-manifest.json", []byte(manifest), 0o644)
	if err := a.run([]string{"validate", "--local"}); err != nil {
		t.Fatal(err, out.String())
	}
	if !strings.Contains(out.String(), "Local check passed") || !strings.Contains(errs.String(), "mozaik.sources.lock.json") {
		t.Fatal(out.String(), errs.String())
	}
	if _, err := os.Stat("configurations/default/mozaik.sources.lock.json"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("configurations/default/modules/crm"); err == nil {
		t.Fatal("the package folder is left as it is")
	}
	// The tenant receives an ordinary package.
	p, _ := a.loadProject("")
	p.rememberTenant("https://api.example.test/api/v1", "349b6781-b78e-4a89-8dd3-8876a7b0ed24", "")
	if err := a.run([]string{"validate"}); err != nil || r.validated != 1 {
		t.Fatal(err, out.String())
	}
	z, err := zip.NewReader(bytes.NewReader(r.archive), int64(len(r.archive)))
	if err != nil {
		t.Fatal(err)
	}
	sent := map[string]string{}
	for _, f := range z.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		sent[f.Name] = string(b)
	}
	if _, ok := sent["modules/crm/manifest.json"]; !ok {
		t.Fatal(sent)
	}
	if _, ok := sent["modules/base/src/intake-profiles/default-intake.json"]; !ok {
		t.Fatal(sent)
	}
	if m := sent["package-manifest.json"]; strings.Contains(m, "source") || !strings.Contains(m, `"path": "modules/crm"`) {
		t.Fatal(m)
	}
	if _, ok := sent["mozaik.sources.lock.json"]; ok {
		t.Fatal("the lock is not sent")
	}
	// Issues in a module from a source say where its file is.
	os.WriteFile("shared/base/src/intake-profiles/default-intake.json", []byte("{"), 0o644)
	out.Reset()
	if err := a.run([]string{"validate", "--local"}); err == nil || !strings.Contains(out.String(), "modules/base/src/intake-profiles/default-intake.json (../../shared/base/src/intake-profiles/default-intake.json)") {
		t.Fatal(err, out.String())
	}
	out.Reset()
	if err := a.run([]string{"sources", "update", "--key", "crm"}); err != nil || !strings.Contains(out.String(), "crm: "+repo+" v1.0.0 -> ") || !strings.Contains(out.String(), "(unchanged)") {
		t.Fatal(err, out.String())
	}
	if err := a.run([]string{"sources", "update", "--key", "absent"}); err == nil {
		t.Fatal("an unknown key is refused")
	}
}

func TestSourcesAssembleWritesWhatTheTenantReceives(t *testing.T) {
	a, out, errs, _ := harness(t)
	a.sourceCache = t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", root})
	in(t, root)
	pkgDir := "configurations/default"
	// Not sent: hidden files, build folders and a module folder no selection names.
	os.MkdirAll(pkgDir+"/.idea", 0o755)
	os.WriteFile(pkgDir+"/.idea/workspace.xml", []byte("x"), 0o644)
	os.MkdirAll(pkgDir+"/modules/unused", 0o755)
	os.WriteFile(pkgDir+"/modules/unused/manifest.json", []byte("{}"), 0o644)
	read := func(dir string) map[string]string {
		files := map[string]string{}
		filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				rel, _ := filepath.Rel(dir, p)
				b, _ := os.ReadFile(p)
				files[filepath.ToSlash(rel)] = string(b)
			}
			return nil
		})
		return files
	}
	// Without sources: what the tenant receives, from this project's package.
	plain := filepath.Join(t.TempDir(), "plain")
	if err := a.run([]string{"sources", "assemble", "--out", plain}); err != nil {
		t.Fatal(err)
	}
	got := read(plain)
	manifestBefore, _ := os.ReadFile(pkgDir + "/package-manifest.json")
	if got["package-manifest.json"] != string(manifestBefore) || got["modules/base/manifest.json"] == "" || got["checksums.sha256"] == "" {
		t.Fatal(got)
	}
	for name := range got {
		if strings.HasPrefix(name, ".idea/") || strings.HasPrefix(name, "modules/unused/") {
			t.Fatal("not sent, not written:", name)
		}
	}
	// An existing file or a non-empty folder is refused; the package folder too.
	file := filepath.Join(t.TempDir(), "file")
	os.WriteFile(file, []byte("x"), 0o644)
	for _, target := range []string{file, plain, pkgDir + "/out"} {
		if err := a.run([]string{"sources", "assemble", "--out", target}); err == nil {
			t.Fatal("refused:", target)
		}
	}
	if err := a.run([]string{"sources", "assemble"}); err == nil {
		t.Fatal("--out is required")
	}
	// With a local path source and a git source.
	os.MkdirAll("shared", 0o755)
	if err := os.Rename(pkgDir+"/modules/base", "shared/base"); err != nil {
		t.Fatal(err)
	}
	os.WriteFile("shared/base/.notes", []byte("never sent"), 0o644)
	repo := filepath.Join(t.TempDir(), "repo")
	os.MkdirAll(filepath.Join(repo, "modules/crm"), 0o755)
	os.WriteFile(filepath.Join(repo, "modules/crm/manifest.json"), []byte(`{"apiVersion":"mozaik.kudeta.io/tenant-configuration-module/v1",`+
		`"kind":"TenantConfigurationModule","metadata":{"key":"crm","name":"CRM"},"definitionNamespace":"crm",`+
		`"role":"business-capability","definitions":{}}`), 0o644)
	gitRun := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(b))
		}
	}
	gitRun("init", "--quiet")
	gitRun("add", "--all")
	gitRun("commit", "--quiet", "-m", "crm")
	gitRun("tag", "v1.0.0")
	manifest := `{"apiVersion":"mozaik.kudeta.io/tenant-configuration-package/v2","kind":"TenantConfigurationPackage",` +
		`"metadata":{"key":"example","version":"1.0.0","name":"example"},"modules":[` +
		`{"namespace":"base","key":"base","source":{"path":"../../shared/base"}},` +
		`{"namespace":"crm","key":"crm","source":{"git":` + strconv.Quote(repo) + `,"ref":"v1.0.0","dir":"modules/crm"}}]}`
	os.WriteFile(pkgDir+"/package-manifest.json", []byte(manifest), 0o644)
	assembled := filepath.Join(t.TempDir(), "assembled")
	os.MkdirAll(assembled, 0o755) // an empty folder is accepted
	out.Reset()
	if err := a.run([]string{"sources", "assemble", "--out", assembled, pkgDir}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errs.String(), "mozaik.sources.lock.json") || !strings.Contains(out.String(), "Wrote ") {
		t.Fatal(out.String(), errs.String())
	}
	if _, err := os.Stat(pkgDir + "/mozaik.sources.lock.json"); err != nil {
		t.Fatal("the lock is written as by validate", err)
	}
	got = read(assembled)
	if m := got["package-manifest.json"]; strings.Contains(m, "source") || !strings.Contains(m, `"path": "modules/crm"`) || !strings.Contains(m, `"path": "modules/base"`) {
		t.Fatal(m)
	}
	if got["modules/crm/manifest.json"] == "" || got["modules/base/src/intake-profiles/default-intake.json"] == "" {
		t.Fatal(got)
	}
	for _, name := range []string{"mozaik.sources.lock.json", "modules/base/.notes"} {
		if _, ok := got[name]; ok {
			t.Fatal("not sent, not written:", name)
		}
	}
	// The same bytes as the archive validate sends.
	archive, err := a.sourceArchive(&project{pkg: pkgDir})
	if err != nil {
		t.Fatal(err)
	}
	z, _ := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if len(z.File) != len(got) {
		t.Fatal(len(z.File), len(got))
	}
	for _, f := range z.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		if got[f.Name] != string(b) {
			t.Fatal("differs from the archive:", f.Name)
		}
	}
	// A source the checks refuse writes nothing.
	os.WriteFile(pkgDir+"/package-manifest.json", []byte(strings.Replace(manifest, `"v1.0.0"`, `"main"`, 1)), 0o644)
	refused := filepath.Join(t.TempDir(), "refused")
	if err := a.run([]string{"sources", "assemble", "--out", refused, pkgDir}); err == nil || !strings.Contains(err.Error(), "sources update --key crm") {
		t.Fatal(err)
	}
	if _, err := os.Stat(refused); err == nil {
		t.Fatal("nothing is written when assembly fails")
	}
}

func TestHooksAreIgnoredWithANoticeAndTheirCommandsAreGone(t *testing.T) {
	a, _, errs, _ := harness(t)
	project := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", project})
	in(t, project)
	p, _ := a.loadProject("")
	hooks := p.config
	hooks.Set("hooks", map[string]any{"seed": []any{"seed.py"}})
	data, _ := json.MarshalIndent(p.doc, "", "  ")
	os.WriteFile("mozaik.json", data, 0o644)
	if err := a.run([]string{"validate", "--local"}); err != nil {
		t.Fatal(err)
	}
	if strings.Count(errs.String(), "hooks in mozaik.json are ignored") != 1 {
		t.Fatal(errs.String())
	}
	for _, command := range []string{"test", "run-script"} {
		if err := a.run([]string{command}); err == nil || !strings.Contains(err.Error(), "removed in 0.3.0") {
			t.Fatal(command, err)
		}
	}
}

func TestActivateAsksForTheVersionLabelUnlessYesIsGiven(t *testing.T) {
	a, out, _, r := harness(t)
	project := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", project})
	in(t, project)
	p, _ := a.loadProject("")
	p.rememberTenant("https://api.example.test/api/v1", "349b6781-b78e-4a89-8dd3-8876a7b0ed24", "")
	r.review.Snapshot = tenant.Entry{Configuration: tenant.Configuration{ID: "v2", VersionLabel: "2.0.0", PackageContentHash: "h"},
		Revision: "3", ActiveConfigurationID: "v1"}
	r.review.Validation.Valid, r.review.Plan.ActivationAllowed = true, true
	if err := a.run([]string{"activate", "v2"}); err == nil || !strings.Contains(err.Error(), "--yes") || r.activated != 0 {
		t.Fatal("a script must pass --yes", err, out.String())
	}
	a.interactive = true
	a.in = strings.NewReader("1.0.0\n")
	if err := a.run([]string{"activate", "v2"}); err == nil || r.activated != 0 {
		t.Fatal("a wrong answer activates nothing", err)
	}
	a.in = strings.NewReader("2.0.0\n")
	if err := a.run([]string{"activate", "v2"}); err != nil || r.activated != 1 || !strings.Contains(out.String(), "state: ACTIVATED") {
		t.Fatal(err, out.String())
	}
	a.interactive = false
	r.active = "v1"
	if err := a.run([]string{"activate", "v2", "--yes"}); err != nil || r.activated != 2 {
		t.Fatal(err)
	}
	if err := a.run([]string{"review", "v2"}); err != nil || !strings.Contains(out.String(), "activation: allowed") {
		t.Fatal(err, out.String())
	}
	r.review.Plan.ActivationAllowed = false
	if err := a.run([]string{"review", "v2"}); err == nil || !strings.Contains(out.String(), "activation: blocked") {
		t.Fatal("a blocked review fails", err)
	}
}

func TestSeedPreviewsAndAsksBeforeCreating(t *testing.T) {
	a, out, _, r := harness(t)
	project := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", project})
	in(t, project)
	p, _ := a.loadProject("")
	p.rememberTenant("https://api.example.test/api/v1", "349b6781-b78e-4a89-8dd3-8876a7b0ed24", "")
	if err := a.run([]string{"seed", "v2", "--dry-run"}); err != nil || len(r.seeded) != 1 || !r.seeded[0] ||
		!strings.Contains(out.String(), "would create 2 item(s)") ||
		!strings.Contains(out.String(), "relation network MEMBER_OF it") {
		t.Fatal("a dry run only previews", err, r.seeded, out.String())
	}
	if err := a.run([]string{"seed", "v2"}); err == nil || !strings.Contains(err.Error(), "--yes") || len(r.seeded) != 2 {
		t.Fatal("a script must pass --yes", err, r.seeded)
	}
	a.interactive = true
	a.in = strings.NewReader("n\n")
	if err := a.run([]string{"seed", "v2"}); err == nil || len(r.seeded) != 3 {
		t.Fatal("no creates nothing", err, r.seeded)
	}
	a.in = strings.NewReader("y\n")
	if err := a.run([]string{"seed", "v2"}); err != nil || len(r.seeded) != 5 || r.seeded[4] {
		t.Fatal(err, r.seeded)
	}
	if !strings.Contains(out.String(), "created 1 item(s)") {
		t.Fatal(out.String())
	}
}

func TestAPasswordSignInReadsThePasswordOnlyFromStandardInput(t *testing.T) {
	a, _, _, _ := harness(t)
	project := filepath.Join(t.TempDir(), "example")
	a.run([]string{"init", project})
	in(t, project)
	for _, args := range [][]string{
		{"tenant", "login", "--api-url", "https://api.example.test/api/v1", "--username", "admin@example.com"},
		{"tenant", "login", "--api-url", "https://api.example.test/api/v1", "--password-stdin"},
	} {
		if err := a.run(args); err == nil || !strings.Contains(err.Error(), "--password-stdin go together") {
			t.Fatal(args, err)
		}
	}
}

func TestAReviewNamesWhatEachChangeLineCounts(t *testing.T) {
	if got := changedKeys(nil, []string{"starter.document"}, nil); got != " (-starter.document)" {
		t.Errorf("%q", got)
	}
	got := changedKeys([]string{"a", "b", "c", "d", "e", "f", "g"}, nil, []string{"x"})
	if got != " (+a, +b, +c, +d, +e and 2 more; ~x)" {
		t.Errorf("%q", got)
	}
	if got := changedKeys(nil, nil, nil); got != "" {
		t.Errorf("%q", got)
	}
}
