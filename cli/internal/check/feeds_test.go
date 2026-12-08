package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withFeed adds a dataset with one feed reading connection, and a connection of the given
// provider, to the dashboard example.
func withFeed(t *testing.T, feed map[string]any, connection, provider string) string {
	t.Helper()
	dir := example(t, "dashboard-package")
	module := filepath.Join(dir, "modules/base")
	edit(t, filepath.Join(module, "manifest.json"), func(v map[string]any) {
		d := v["definitions"].(map[string]any)
		d["datasets"], d["integrations"] = "src/datasets", "src/integrations"
	})
	write := func(path string) {
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, []byte(`{}`), 0o644)
	}
	write(filepath.Join(module, "src/datasets/pilotage.json"))
	edit(t, filepath.Join(module, "src/datasets/pilotage.json"), func(v map[string]any) {
		v["key"], v["name"] = "base.pilotage", "pilotage"
		v["tables"] = []any{map[string]any{"name": "tasks", "key": []any{"task_id"},
			"columns": []any{map[string]any{"name": "task_id", "type": "STRING"}}}}
		feed["key"], feed["table"], feed["connectionKey"] = "erp", "tasks", "erp-db"
		v["feeds"] = []any{feed}
	})
	write(filepath.Join(module, "src/integrations/connections/c.json"))
	os.WriteFile(filepath.Join(module, "src/integrations/settings.json"),
		[]byte(`{"apiVersion":"mozaik.kudeta.io/integrations/v1","kind":"IntegrationModule"}`), 0o644)
	edit(t, filepath.Join(module, "src/integrations/connections/c.json"), func(v map[string]any) {
		v["key"], v["name"], v["providerType"] = connection, "Source", provider
		if provider == "JDBC" {
			v["baseUrl"] = "jdbc:postgresql://db.example/erp"
			v["auth"] = map[string]any{"mode": "PASSWORD", "username": "reader", "passwordSecretRef": "erp.password"}
		} else {
			v["baseUrl"] = "https://api.example"
		}
	})
	return dir
}

func TestAFeedReadsADeclaredConnectionOfItsKind(t *testing.T) {
	sql := map[string]any{"sql": "SELECT id AS task_id FROM tasks"}
	issues, err := contracts(t).Package(withFeed(t, sql, "erp-db", "JDBC"))
	if err != nil || len(issues) > 0 {
		t.Fatalf("%v %v", err, issues)
	}
	for _, c := range []struct{ connection, provider, want string }{
		{"other", "JDBC", "no integrations module of this package declares"},
		{"erp-db", "HTTP", "must have providerType JDBC (it has HTTP)"},
	} {
		issues, err := contracts(t).Package(withFeed(t, map[string]any{"sql": "SELECT 1"}, c.connection, c.provider))
		if err != nil || len(issues) != 1 || !strings.Contains(issues[0].Message, c.want) || issues[0].Severity != "" {
			t.Fatalf("%s: %v %v", c.want, err, issues)
		}
	}
}

func TestAJdbcConnectionMustUseAPasswordSecret(t *testing.T) {
	dir := withFeed(t, map[string]any{"sql": "SELECT 1"}, "erp-db", "JDBC")
	edit(t, filepath.Join(dir, "modules/base/src/integrations/connections/c.json"), func(v map[string]any) {
		v["baseUrl"] = "jdbc:mysql://db.example/erp"
		v["auth"] = map[string]any{"mode": "PASSWORD", "username": "reader", "password": "pw"}
	})
	issues, err := contracts(t).Package(dir)
	if err != nil || len(issues) < 2 {
		t.Fatalf("%v %v", err, issues)
	}
}

func withFeedSchedule(t *testing.T, input map[string]any) string {
	t.Helper()
	dir := withFeed(t, map[string]any{"sql": "SELECT id AS task_id FROM tasks"}, "erp-db", "JDBC")
	module := filepath.Join(dir, "modules/base")
	edit(t, filepath.Join(module, "manifest.json"), func(v map[string]any) {
		v["definitions"].(map[string]any)["schedules"] = "src/schedules"
	})
	os.MkdirAll(filepath.Join(module, "src/schedules"), 0o755)
	os.WriteFile(filepath.Join(module, "src/schedules/erp.json"), []byte(`{}`), 0o644)
	edit(t, filepath.Join(module, "src/schedules/erp.json"), func(v map[string]any) {
		v["id"], v["label"], v["enabled"] = "base.erp-nightly", "ERP feed", true
		v["trigger"] = map[string]any{"type": "DAILY", "time": "02:00", "timezone": "Europe/Zurich"}
		v["action"] = map[string]any{"actionKey": "platform.dataset.runFeed", "input": input}
	})
	return dir
}

func TestAFeedScheduleNamesADeclaredFeed(t *testing.T) {
	issues, err := contracts(t).Package(withFeedSchedule(t, map[string]any{"dataset": "pilotage", "feed": "erp"}))
	if err != nil || len(issues) > 0 {
		t.Fatalf("%v %v", err, issues)
	}
	issues, err = contracts(t).Package(withFeedSchedule(t, map[string]any{"dataset": "pilotage", "feed": "crm"}))
	if err != nil || len(issues) != 1 || !strings.Contains(issues[0].Message, "runs feed pilotage.crm, which no dataset") {
		t.Fatalf("%v %v", err, issues)
	}
	issues, err = contracts(t).Package(withFeedSchedule(t, map[string]any{"dataset": "pilotage", "feed": "erp", "tenantId": "x"}))
	if err != nil || len(issues) == 0 {
		t.Fatalf("extra input must be refused: %v %v", err, issues)
	}
}
