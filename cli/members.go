package main

import (
	"errors"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

const membersUsage = `Usage: mozaik members [TEXT] [--json]

List the tenant's members with their user id, the id a configuration names where it needs a
person or service account: a schedule's policy.runAsUserId, an agent's service actor. TEXT
keeps the members whose e-mail or name contains it. Reads only.`

func (a app) membersCommand(args []string, config string) error {
	fs := newFlags("members", membersUsage, a)
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) > 1 {
		return usageError{"members takes at most one search text"}
	}
	p, err := a.loadProject(config)
	if err != nil {
		return err
	}
	u, t, err := tenant.Connection(p.config.Object("tenant"), "", "")
	if err != nil {
		return err
	}
	client, ok := a.tenant(u, t).(tenant.Members)
	if !ok {
		return errors.New("this tenant client cannot list members")
	}
	list, err := client.MemberList()
	if err != nil {
		return err
	}
	if len(positional) == 1 {
		want := strings.ToLower(positional[0])
		kept := list[:0]
		for _, m := range list {
			if strings.Contains(strings.ToLower(m.Email), want) || strings.Contains(strings.ToLower(m.DisplayName), want) {
				kept = append(kept, m)
			}
		}
		list = kept
	}
	if *asJSON {
		return a.printJSON(list)
	}
	if len(list) == 0 {
		fmt.Fprintln(a.out, "No member matches")
		return nil
	}
	w := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	for _, m := range list {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", m.ID, m.Email, m.DisplayName, m.Role, m.MembershipType, m.Status)
	}
	return w.Flush()
}
