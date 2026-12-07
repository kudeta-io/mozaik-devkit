package check

import (
	"fmt"
	"sort"
)

// A dataset feed reads through an integration connection of the same package: a JDBC
// connection for sql, an HTTP one for http. The tenant only finds a mismatch when the feed
// runs, so the local check reports it. A schedule that runs a feed (platform.dataset.runFeed)
// must name one the package declares; the tenant's validation also refuses one that fires more
// often than every 5 minutes.

type feedRef struct {
	file, dataset, key, connection string
	sql, http                      bool
}

func (r *run) collectConnection(value any) {
	c, _ := value.(map[string]any)
	key, _ := c["key"].(string)
	if key == "" {
		return
	}
	if r.connections == nil {
		r.connections = map[string]string{}
	}
	provider, _ := c["providerType"].(string)
	r.connections[key] = provider
}

func (r *run) collectFeeds(file string, value any) {
	d, _ := value.(map[string]any)
	dataset, _ := d["name"].(string)
	feeds, _ := d["feeds"].([]any)
	for _, item := range feeds {
		f, _ := item.(map[string]any)
		key, _ := f["key"].(string)
		connection, _ := f["connectionKey"].(string)
		_, sql := f["sql"]
		_, http := f["http"]
		r.feeds = append(r.feeds, feedRef{file: file, dataset: dataset, key: key, connection: connection, sql: sql, http: http})
	}
}

type feedSchedule struct{ file, id, dataset, feed string }

func (r *run) collectSchedule(file string, value any) {
	s, _ := value.(map[string]any)
	action, _ := s["action"].(map[string]any)
	if key, _ := action["actionKey"].(string); key != "platform.dataset.runFeed" {
		return
	}
	input, _ := action["input"].(map[string]any)
	id, _ := s["id"].(string)
	dataset, _ := input["dataset"].(string)
	feed, _ := input["feed"].(string)
	r.feedSchedules = append(r.feedSchedules, feedSchedule{file: file, id: id, dataset: dataset, feed: feed})
}

func (r *run) checkFeeds() {
	sort.SliceStable(r.feeds, func(i, j int) bool { return r.feeds[i].file < r.feeds[j].file })
	for _, f := range r.feeds {
		provider, found := r.connections[f.connection]
		where := fmt.Sprintf("Feed %s.%s", f.dataset, f.key)
		switch {
		case !found:
			r.add(f.file, "", "", where+" reads connection "+f.connection+", which no integrations module of this package declares")
		case f.sql && provider != "JDBC":
			r.add(f.file, "", "", where+" uses sql, so its connection "+f.connection+" must have providerType JDBC (it has "+quoted(provider)+")")
		case f.http && provider != "HTTP":
			r.add(f.file, "", "", where+" uses http, so its connection "+f.connection+" must have providerType HTTP (it has "+quoted(provider)+")")
		}
	}
	declared := map[string]bool{}
	for _, f := range r.feeds {
		declared[f.dataset+"."+f.key] = true
	}
	for _, s := range r.feedSchedules {
		if !declared[s.dataset+"."+s.feed] {
			r.add(s.file, "", "", "Schedule "+s.id+" runs feed "+s.dataset+"."+s.feed+", which no dataset of this package declares")
		}
	}
}

func quoted(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
