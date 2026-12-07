package main

import (
	"strings"
	"testing"
	"time"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

// feedTenant answers feed calls: a run is PENDING, then RUNNING, then what finish says.
type feedTenant struct {
	*datasetTenant
	asked  []bool
	polls  int
	finish tenant.FeedRun
}

func (f *feedTenant) FeedList(string) ([]tenant.FeedInfo, error) {
	return []tenant.FeedInfo{{Dataset: "pilotage", Key: "erp", Table: "tasks", Mode: "UPSERT", ConnectionKey: "erp-db"}}, nil
}
func (f *feedTenant) FeedRun(dataset, feed string, dryRun bool) (tenant.FeedRun, error) {
	f.asked = append(f.asked, dryRun)
	return tenant.FeedRun{ID: "run-1", Dataset: dataset, Feed: feed, Status: "PENDING", DryRun: dryRun}, nil
}
func (f *feedTenant) FeedRunStatus(string) (tenant.FeedRun, error) {
	f.polls++
	if f.polls == 1 {
		return tenant.FeedRun{ID: "run-1", Status: "RUNNING"}, nil
	}
	return f.finish, nil
}
func (f *feedTenant) FeedRuns(string, string, int) ([]tenant.FeedRun, error) {
	return []tenant.FeedRun{f.finish}, nil
}

func feedHarness(t *testing.T) (app, *strings.Builder, *feedTenant) {
	a, out, d := datasetHarness(t)
	f := &feedTenant{datasetTenant: d}
	a.tenant = func(string, string) tenant.Activator { return f }
	feedPoll = time.Millisecond
	return a, out, f
}

func TestFeedRunWaitsAndReportsCounts(t *testing.T) {
	a, out, f := feedHarness(t)
	f.finish = tenant.FeedRun{ID: "run-1", Status: "SUCCEEDED", Trigger: "MANUAL", Received: 3, Inserted: 2, Updated: 1}
	if err := a.run([]string{"dataset", "feed", "run", "pilotage", "erp"}); err != nil {
		t.Fatal(err)
	}
	if len(f.asked) != 1 || f.asked[0] || f.polls != 2 {
		t.Fatal(f.asked, f.polls)
	}
	if !strings.Contains(out.String(), "succeeded: 3 received, 2 inserted, 1 updated") {
		t.Fatal(out.String())
	}
}

func TestFeedDryRunPrintsThePreviewAndAFailureFails(t *testing.T) {
	a, out, f := feedHarness(t)
	f.finish = tenant.FeedRun{ID: "run-1", Status: "SUCCEEDED", DryRun: true, Received: 1,
		Preview: []map[string]any{{"task_id": "7", "title": nil}}}
	if err := a.run([]string{"dataset", "feed", "run", "pilotage", "erp", "--dry-run"}); err != nil {
		t.Fatal(err)
	}
	if !f.asked[0] || !strings.Contains(out.String(), "task_id\ttitle\n7\tNULL") {
		t.Fatal(out.String())
	}
	reason := "The platform does not allow feeds to reach postgresql://db:5432"
	f.polls = 0
	f.finish = tenant.FeedRun{ID: "run-1", Status: "FAILED", Error: &reason}
	err := a.run([]string{"dataset", "feed", "run", "pilotage", "erp"})
	if err == nil || !strings.Contains(out.String(), "failed: "+reason) {
		t.Fatal(err, out.String())
	}
}

func TestFeedListShowsEachFeed(t *testing.T) {
	a, out, _ := feedHarness(t)
	if err := a.run([]string{"dataset", "feed", "list"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "pilotage.erp -> tasks (UPSERT, connection erp-db)") {
		t.Fatal(out.String())
	}
}
