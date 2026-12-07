package tenant

import (
	"strings"
	"testing"
)

func stubMemberships(t *testing.T, body string) {
	t.Helper()
	previous := request
	t.Cleanup(func() { request = previous })
	request = func(method, target string, _ []byte, headers map[string]string) (response, error) {
		if method != "GET" || !strings.HasSuffix(target, "/me/tenants") || headers["Authorization"] != "Bearer token" {
			t.Fatalf("unexpected call %s %s", method, target)
		}
		return response{status: 200, body: []byte(body)}, nil
	}
}

const two = `[
 {"tenantId":"611e03e8-2e77-4886-a1be-8282d6f7c31d","tenantKey":"tonito","tenantName":"Tonito","membershipRole":"TENANT_ADMIN","tenantStatus":"ACTIVE"},
 {"tenantId":"7622581a-e284-4937-85f6-1d9d6c6d3181","tenantKey":"acme","tenantName":"Acme Ltd","membershipRole":"MEMBER","tenantStatus":"ACTIVE"},
 {"tenantId":"00000000-0000-0000-0000-000000000001","tenantKey":"gone","tenantName":"Gone","tenantStatus":"DEACTIVATED"}]`

func TestTheUsersTenantsAreListedByNameWithoutDeactivatedOnes(t *testing.T) {
	stubMemberships(t, two)
	tenants, err := memberships("https://api.example.test/api/v1", "token")
	if err != nil {
		t.Fatal(err)
	}
	if len(tenants) != 2 || tenants[0].Label() != "Acme Ltd (acme)" || tenants[1].Label() != "Tonito" {
		t.Fatalf("got %+v", tenants)
	}
}

func TestATenantIsPickedByKeyIdOrChoice(t *testing.T) {
	stubMemberships(t, two)
	tenants, _ := memberships("https://api.example.test/api/v1", "token")

	if m, err := pick(tenants, "TONITO", nil); err != nil || m.ID != "611e03e8-2e77-4886-a1be-8282d6f7c31d" {
		t.Fatalf("by key: %+v %v", m, err)
	}
	if m, err := pick(tenants, "7622581A-E284-4937-85F6-1D9D6C6D3181", nil); err != nil || m.Key != "acme" {
		t.Fatalf("by id: %+v %v", m, err)
	}
	if _, err := pick(tenants, "gone", nil); err == nil || !strings.Contains(err.Error(), "Your tenants: acme, tonito") {
		t.Fatalf("not a member: %v", err)
	}
	if _, err := pick(tenants, "", nil); err == nil || !strings.Contains(err.Error(), "pass --tenant") {
		t.Fatalf("several, nobody to ask: %v", err)
	}
	asked := 0
	m, err := pick(tenants, "", func(list []Membership) (Membership, error) { asked = len(list); return list[1], nil })
	if err != nil || asked != 2 || m.Key != "tonito" {
		t.Fatalf("chosen: %+v %v asked=%d", m, err, asked)
	}
	if m, err := pick(tenants[:1], "", nil); err != nil || m.Key != "acme" {
		t.Fatalf("only one: %+v %v", m, err)
	}
	if _, err := pick(nil, "", nil); err == nil || !strings.Contains(err.Error(), "no active tenant") {
		t.Fatalf("none: %v", err)
	}
}
