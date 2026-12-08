package tenant

// Members lists the tenant's members, for the user ids a configuration names (a schedule's
// policy.runAsUserId, an agent's service actor).
type Members interface {
	MemberList() ([]Member, error)
}

type Member struct {
	ID             string `json:"id"`
	DisplayName    string `json:"displayName"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	Status         string `json:"status"`
	MembershipType string `json:"membershipType"`
}

func (t HTTP) MemberList() ([]Member, error) {
	r, err := t.call("GET", "/workspace/users", nil, "", nil)
	if err != nil {
		return nil, err
	}
	var list struct {
		Users []Member `json:"users"`
	}
	return list.Users, decoded(r, "Listing members", &list)
}
