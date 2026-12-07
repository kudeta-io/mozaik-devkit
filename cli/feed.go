package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

const feedUsage = `Usage: mozaik dataset feed <command> [options]

Dataset feeds fill a table from a database or HTTP API the tenant's integration
connections reach. The active configuration declares them (datasets[].feeds); a
tenant schedule runs them (action platform.dataset.runFeed), or you do:

  list [DATASET]                 The active feeds and each one's latest run
  run DATASET FEED [--dry-run]   Run a feed now and wait for the result
  runs DATASET FEED              The feed's recent runs

A dry run reads the first rows into a preview and changes nothing.
`

// feedPoll is how often run waits for the result, and feedWait how long.
var (
	feedPoll = 2 * time.Second
	feedWait = 15 * time.Minute
)

func (a app) feedCommand(args []string, config string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(a.out, feedUsage)
		if len(args) == 0 {
			return usageError{"a feed command is required"}
		}
		return nil
	}
	switch args[0] {
	case "list":
		return a.feedList(args[1:], config)
	case "run":
		return a.feedRun(args[1:], config)
	case "runs":
		return a.feedRuns(args[1:], config)
	}
	return usageError{"unknown feed command " + args[0] + "\n\n" + feedUsage}
}

func (a app) feeds(config string) (tenant.Feeds, error) {
	p, err := a.loadProject(config)
	if err != nil {
		return nil, err
	}
	u, t, err := tenant.Connection(p.config.Object("tenant"), "", "")
	if err != nil {
		return nil, err
	}
	client, ok := a.tenant(u, t).(tenant.Feeds)
	if !ok {
		return nil, errors.New("this tenant client cannot reach dataset feeds")
	}
	return client, nil
}

func (a app) feedList(args []string, config string) error {
	fs := newFlags("dataset feed list", "Usage: mozaik dataset feed list [DATASET] [--json]\n\nList the active feeds with their latest run.", a)
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 1 {
		return usageError{"dataset feed list takes at most a dataset"}
	}
	dataset := ""
	if len(positional) == 1 {
		dataset = positional[0]
	}
	client, err := a.feeds(config)
	if err != nil {
		return err
	}
	list, err := client.FeedList(dataset)
	if err != nil {
		return err
	}
	if *asJSON {
		return a.printJSON(list)
	}
	if len(list) == 0 {
		fmt.Fprintln(a.out, "No feeds: the active configuration declares none")
	}
	for _, f := range list {
		last := "never ran"
		if f.LastRun != nil {
			last = "last run " + summary(*f.LastRun)
		}
		fmt.Fprintf(a.out, "%s.%s -> %s (%s, connection %s)\n  %s\n", f.Dataset, f.Key, f.Table, f.Mode, f.ConnectionKey, last)
	}
	return nil
}

func (a app) feedRun(args []string, config string) error {
	fs := newFlags("dataset feed run", `Usage: mozaik dataset feed run DATASET FEED [--dry-run] [--no-wait] [--json]

Ask the platform to run a feed now and wait for it to finish. A dry run reads the
first rows into a preview and changes nothing; use it to check a new feed.`, a)
	dryRun := fs.Bool("dry-run", false, "Read a preview of the first rows and change nothing")
	noWait := fs.Bool("no-wait", false, "Return once the run is requested")
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 2 {
		return usageError{"dataset feed run needs DATASET and FEED"}
	}
	client, err := a.feeds(config)
	if err != nil {
		return err
	}
	run, err := client.FeedRun(positional[0], positional[1], *dryRun)
	if err != nil {
		return err
	}
	if !*noWait {
		deadline := time.Now().Add(feedWait)
		for run.Status == "PENDING" || run.Status == "RUNNING" {
			if time.Now().After(deadline) {
				return fmt.Errorf("run %s is still %s; see mozaik dataset feed runs %s %s", run.ID, strings.ToLower(run.Status), positional[0], positional[1])
			}
			time.Sleep(feedPoll)
			if run, err = client.FeedRunStatus(run.ID); err != nil {
				return err
			}
		}
	}
	if *asJSON {
		if err := a.printJSON(run); err != nil {
			return err
		}
	} else {
		fmt.Fprintln(a.out, "run "+run.ID+": "+summary(run))
		if run.DryRun && run.Status == "SUCCEEDED" {
			a.printPreview(run.Preview)
		}
	}
	if run.Status == "FAILED" {
		return errors.New("the run failed")
	}
	return nil
}

func (a app) feedRuns(args []string, config string) error {
	fs := newFlags("dataset feed runs", "Usage: mozaik dataset feed runs DATASET FEED [--limit N] [--json]\n\nList the feed's recent runs, newest first.", a)
	limit := fs.Int("limit", 10, "Runs to list (1 to 100)")
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 2 {
		return usageError{"dataset feed runs needs DATASET and FEED"}
	}
	client, err := a.feeds(config)
	if err != nil {
		return err
	}
	runs, err := client.FeedRuns(positional[0], positional[1], *limit)
	if err != nil {
		return err
	}
	if *asJSON {
		return a.printJSON(runs)
	}
	if len(runs) == 0 {
		fmt.Fprintln(a.out, "The feed never ran")
	}
	for _, r := range runs {
		at := ""
		if r.CreatedAt != nil {
			at = *r.CreatedAt + "  "
		}
		fmt.Fprintf(a.out, "%s%s %s\n", at, strings.ToLower(r.Trigger), summary(r))
	}
	return nil
}

// summary says what a run did in one line.
func summary(r tenant.FeedRun) string {
	kind := ""
	if r.DryRun {
		kind = "dry run, "
	}
	switch r.Status {
	case "SUCCEEDED":
		if r.DryRun {
			return fmt.Sprintf("%ssucceeded: read %d row(s)", kind, r.Received)
		}
		return fmt.Sprintf("succeeded: %d received, %d inserted, %d updated, %d unchanged, %d deleted, %d rejected",
			r.Received, r.Inserted, r.Updated, r.Unchanged, r.Deleted, r.Rejected)
	case "FAILED":
		reason := "no reason recorded"
		if r.Error != nil {
			reason = *r.Error
		}
		return kind + "failed: " + reason
	}
	return kind + strings.ToLower(r.Status)
}

func (a app) printPreview(rows []map[string]any) {
	if len(rows) == 0 {
		fmt.Fprintln(a.out, "The source returned no rows")
		return
	}
	var columns []string
	for c := range rows[0] {
		columns = append(columns, c)
	}
	sort.Strings(columns)
	fmt.Fprintln(a.out, strings.Join(columns, "\t"))
	for _, row := range rows {
		cells := make([]string, len(columns))
		for i, c := range columns {
			if row[c] == nil {
				cells[i] = "NULL"
			} else {
				cells[i] = fmt.Sprint(row[c])
			}
		}
		fmt.Fprintln(a.out, strings.Join(cells, "\t"))
	}
}
