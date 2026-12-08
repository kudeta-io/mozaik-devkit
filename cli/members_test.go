package main

import (
	"strings"
	"testing"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

type membersTenant struct{ *datasetTenant }

func (membersTenant) MemberList() ([]tenant.Member, error) {
	return []tenant.Member{
		{ID: "2fb66455-b0db-416d-99d1-5d3f597b49b1", Email: "anna@example.com", DisplayName: "Anna Muster", Role: "TENANT_ADMIN", MembershipType: "HUMAN", Status: "ACTIVE"},
		{ID: "7d1c0f3e-2a44-4b8e-9a51-0c6f2e9d4b11", Email: "robot@example.com", DisplayName: "Schedules", Role: "MEMBER", MembershipType: "SERVICE", Status: "ACTIVE"},
	}, nil
}

func TestMembersListsUserIdsAndFiltersByEmailOrName(t *testing.T) {
	a, out, d := datasetHarness(t)
	a.tenant = func(string, string) tenant.Activator { return membersTenant{d} }
	if err := a.run([]string{"members", "ROBOT"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "7d1c0f3e-2a44-4b8e-9a51-0c6f2e9d4b11") || strings.Contains(out.String(), "anna@") {
		t.Fatal(out.String())
	}
	out.Reset()
	if err := a.run([]string{"members", "--json"}); err != nil || !strings.Contains(out.String(), `"email": "anna@example.com"`) {
		t.Fatal(err, out.String())
	}
}
