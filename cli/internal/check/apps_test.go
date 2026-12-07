package check

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/kit"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/testkit"
)

// withApp adds an app named board to the dashboard example, with the given bundle files.
func withApp(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := example(t, "dashboard-package")
	module := filepath.Join(dir, "modules/base")
	edit(t, filepath.Join(module, "manifest.json"), func(v map[string]any) {
		v["definitions"].(map[string]any)["apps"] = "src/apps"
	})
	// Listed in sorted order: map iteration order would make the issue order random.
	sorted := make([]string, 0, len(files))
	for name := range files {
		sorted = append(sorted, name)
	}
	sort.Strings(sorted)
	names := []any{}
	for _, name := range sorted {
		body := files[name]
		names = append(names, name)
		if body == "" {
			continue // listed, not written
		}
		file := filepath.Join(module, "apps/board", name)
		os.MkdirAll(filepath.Dir(file), 0o755)
		os.WriteFile(file, []byte(body), 0o644)
	}
	os.MkdirAll(filepath.Join(module, "src/apps"), 0o755)
	os.WriteFile(filepath.Join(module, "src/apps/board.json"), []byte(`{}`), 0o644)
	edit(t, filepath.Join(module, "src/apps/board.json"), func(v map[string]any) {
		v["key"], v["name"], v["title"], v["apiVersion"], v["entry"] = "x.board", "board", "Board", 1, "index.html"
		v["files"], v["surfaces"] = names, []any{"page"}
	})
	return dir
}

const sdk = "window.mozaikConnect = function mozaikConnect() {};\n"

func TestASandboxSafeAppHasNoIssues(t *testing.T) {
	dir := withApp(t, map[string]string{
		"index.html":        "<!doctype html><link rel=\"stylesheet\" href=\"app.css\">\n<!-- no style=\"x\" or localStorage here -->\n<script src=\"mozaik-app-sdk.js\"></script>\n<script src=\"app.js\"></script>\n",
		"app.css":           ".bar { color: red }\n",
		"mozaik-app-sdk.js": sdk + "// the SDK itself is not checked: localStorage fetch(\n",
		"app.js":            "// replaces localStorage and fetch( from the artifact\nconst s = \"//not a comment\"; el.style.left = '3px'; el.innerHTML = `<div class=\"g\">${s}</div>`;\nmozaik.storage.get('x'); prefetch(1); img.src = URL.createObjectURL(blob); if (a.download == b) {}\n",
	})
	edit(t, filepath.Join(dir, "modules/base/src/apps/board.json"), func(v map[string]any) {
		v["permissions"] = map[string]any{"storage": true}
	})
	issues, err := contracts(t).Package(dir)
	if err != nil || len(issues) > 0 {
		t.Fatalf("%v %v", err, issues)
	}
}

func TestCallsThePermissionsDoNotGrantAreWarnings(t *testing.T) {
	dir := withApp(t, map[string]string{
		"index.html":        "<!doctype html><script src=\"mozaik-app-sdk.js\"></script><script src=\"app.js\"></script>\n",
		"mozaik-app-sdk.js": sdk,
		"app.js": "await mozaik.datasets.query('gold', 'by_month');\nawait mozaik.datasets.query(\"gold\", \"secret\");\n" +
			"await mozaik.services.start('office.letter', {});\nawait mozaik.services.start('office.other', {});\n" +
			"await mozaik.tasks.list(`office.review`);\nmozaik.storage.get('k');\nmozaik.host.download('a.csv', 'x');\n" +
			"mozaik.datasets.query(name, q);\nawait mozaik.tasks.update(id, {severity: 'danger'}, task.revision);\n",
	})
	edit(t, filepath.Join(dir, "modules/base/src/apps/board.json"), func(v map[string]any) {
		v["permissions"] = map[string]any{
			"datasets": []any{map[string]any{"dataset": "gold", "queries": []any{"by_month"}}},
			"services": []any{"office.letter"},
		}
	})
	issues, err := contracts(t).Package(dir)
	if err != nil || Errors(issues) != 0 {
		t.Fatal(err, issues)
	}
	var got []string
	for _, issue := range issues {
		got = append(got, strings.SplitN(issue.Message, " (Apps page", 2)[0])
	}
	want := []string{
		"line 6: storage.get/set are refused: set permissions.storage to true",
		"line 7: host.download is refused: set permissions.downloads to true",
		"line 4: services.start(\"office.other\") is refused: permissions.services does not list office.other",
		"line 5: tasks calls are refused: list the task definition keys in permissions.tasks",
		"line 9: tasks.update is refused: list the task definition keys in permissions.taskUpdates as well as permissions.tasks",
		"line 2: datasets.query(\"gold\", \"secret\") is refused: permissions.datasets does not grant gold.secret",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s", strings.Join(got, "\n"))
	}
}

func TestAGrantByDatasetKeyCoversQueriesByRuntimeName(t *testing.T) {
	dir := withApp(t, map[string]string{
		"index.html":        "<!doctype html><script src=\"mozaik-app-sdk.js\"></script><script src=\"app.js\"></script>\n",
		"mozaik-app-sdk.js": sdk,
		"app.js":            "mozaik.datasets.query('intake', 'documents_by_month');\nmozaik.datasets.query('intake', 'secret');\n",
	})
	edit(t, filepath.Join(dir, "modules/base/src/apps/board.json"), func(v map[string]any) {
		v["permissions"] = map[string]any{
			"datasets": []any{map[string]any{"dataset": "intake-data", "queries": []any{"documents_by_month"}}},
		}
	})
	issues, err := contracts(t).Package(dir)
	if err != nil || Errors(issues) != 0 {
		t.Fatal(err, issues)
	}
	var got []string
	for _, issue := range issues {
		got = append(got, strings.SplitN(issue.Message, " (Apps page", 2)[0])
	}
	want := "line 2: datasets.query(\"intake\", \"secret\") is refused: permissions.datasets does not grant intake.secret"
	if strings.Join(got, "\n") != want {
		t.Fatalf("got\n%s", strings.Join(got, "\n"))
	}
}

func TestSandboxBreakageIsAWarningWithItsLine(t *testing.T) {
	dir := withApp(t, map[string]string{
		"index.html":        "<!doctype html>\n<style>.x{}</style>\n<script>init()</script>\n<button onclick=\"go()\">Go</button>\n<script src=\"mozaik-app-sdk.js\"></script>\n",
		"mozaik-app-sdk.js": sdk,
		"app.js":            "const a = 1;\nbox.innerHTML = `<div class=\"g\" style=\"left:${x}px\">`;\nlocalStorage.setItem('k', 1);\nwindow.open('https://x');\nfetch('/api');\nlink.innerHTML = '<a href=\"/x\" target=\"_blank\">x</a>';\na.download = 'x.csv';\n",
	})
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	if Errors(issues) != 0 {
		t.Fatalf("only warnings expected: %v", issues)
	}
	var got []string
	for _, issue := range issues {
		got = append(got, filepath.Base(issue.File)+" "+strings.SplitN(issue.Message, ":", 2)[0]+" "+strings.Fields(strings.SplitN(issue.Message, ": ", 2)[1])[0])
	}
	want := []string{
		"app.js line 2 style=\"…\"",
		"app.js line 6 target=\"_blank\"",
		"app.js line 3 localStorage",
		"app.js line 4 window.open",
		"app.js line 5 the",
		"app.js line 7 files",
		"index.html line 3 inline",
		"index.html line 4 on…=",
		"index.html line 2 <style>",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestAnAppWithoutTheSDKOrWithAMissingFileIsAnError(t *testing.T) {
	dir := withApp(t, map[string]string{
		"index.html": "<!doctype html><script src=\"app.js\"></script>\n",
		"app.js":     "",
	})
	issues, err := contracts(t).Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	text := ""
	for _, issue := range issues {
		text += issue.File + ": " + issue.Message + "\n"
	}
	if Errors(issues) != 2 || !strings.Contains(text, "apps/board/app.js: App file is missing") || !strings.Contains(text, "has no Mozaik app SDK") {
		t.Fatal(text)
	}
}

func TestKeysNamedByAConstantAreChecked(t *testing.T) {
	dir := withApp(t, map[string]string{
		"index.html":        "<!doctype html><script src=\"mozaik-app-sdk.js\"></script><script src=\"app.js\"></script>\n",
		"mozaik-app-sdk.js": sdk,
		"app.js": "const DATASET = \"gold\";\nlet QUERY = 'secret', OK = 'by_month';\nvar SERVICE = `office.other`; var TASKS = \"office.audit\";\n" +
			"mozaik.datasets.query(DATASET, OK, {});\nmozaik.datasets.query(DATASET, QUERY);\n" +
			"mozaik.services.start(SERVICE, {});\nmozaik.tasks.list(TASKS, { view: 'all' });\n" +
			"mozaik.datasets.query(DATASET, computed);\nmozaik.datasets.query(config.dataset, QUERY);\n" +
			"var TWICE = 'a'; var TWICE = 'b';\nmozaik.services.start(TWICE, {});\n",
	})
	edit(t, filepath.Join(dir, "modules/base/src/apps/board.json"), func(v map[string]any) {
		v["permissions"] = map[string]any{
			"datasets": []any{map[string]any{"dataset": "gold", "queries": []any{"by_month"}}},
			"services": []any{"office.letter"},
			"tasks":    []any{"office.review"},
		}
	})
	issues, err := contracts(t).Package(dir)
	if err != nil || Errors(issues) != 0 {
		t.Fatal(err, issues)
	}
	var got []string
	for _, issue := range issues {
		got = append(got, strings.SplitN(issue.Message, " (Apps page", 2)[0])
	}
	want := []string{
		"line 6: services.start(\"office.other\") is refused: permissions.services does not list office.other",
		"line 7: tasks.list(\"office.audit\") is refused: permissions.tasks does not list office.audit",
		"line 5: datasets.query(\"gold\", \"secret\") is refused: permissions.datasets does not grant gold.secret",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s", strings.Join(got, "\n"))
	}
}

func TestExampleAppsShipTheKitsSDKUnchanged(t *testing.T) {
	real, err := kit.FromDir(testkit.Devkit())
	if err != nil {
		t.Fatal(err)
	}
	files, err := real.SDK()
	if err != nil {
		t.Fatal(err)
	}
	want := files["runtime/sdk/mozaik-app-sdk.js"]
	copies, _ := filepath.Glob(filepath.Join(testkit.Devkit(), "examples/*/modules/*/apps/*/mozaik-app-sdk.js"))
	if len(want) == 0 || len(copies) == 0 {
		t.Fatalf("the kit's SDK (%d bytes) and an example app with a copy of it (%d)", len(want), len(copies))
	}
	for _, copy := range copies {
		if data, _ := os.ReadFile(copy); !bytes.Equal(data, want) {
			t.Errorf("%s differs from the kit's runtime/sdk/mozaik-app-sdk.js: copy it again", copy)
		}
	}
}
