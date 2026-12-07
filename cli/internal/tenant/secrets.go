package tenant

import (
	"encoding/json"
	"net/url"
)

// Secrets lists the tenant's declared secrets and sets or removes their values (tenant
// owners and administrators only). Values are sent, never read back: the tenant only says
// whether one is configured.
type Secrets interface {
	SecretList() ([]Secret, error)
	SecretSet(key, value string) (Secret, error)
	SecretUnset(key string) (Secret, error)
}

type Secret struct {
	Key            string  `json:"key"`
	Name           string  `json:"name"`
	Description    string  `json:"description"`
	Type           string  `json:"type"`
	Required       bool    `json:"required"`
	Scope          string  `json:"scope"`
	Configured     bool    `json:"configured"`
	Source         string  `json:"source"`
	ValueUpdatedAt *string `json:"valueUpdatedAt"`
}

func (t HTTP) SecretList() ([]Secret, error) {
	r, err := t.call("GET", "/secrets", nil, "", nil)
	if err != nil {
		return nil, err
	}
	var list struct {
		Items []Secret `json:"items"`
	}
	return list.Items, decoded(r, "Listing secrets", &list)
}

func (t HTTP) SecretSet(key, value string) (Secret, error) {
	data, _ := json.Marshal(map[string]string{"value": value})
	r, err := t.call("PUT", "/secrets/"+url.PathEscape(key)+"/value", data, "application/json", nil)
	if err != nil {
		return Secret{}, err
	}
	var s Secret
	return s, decoded(r, "Setting secret "+key, &s)
}

func (t HTTP) SecretUnset(key string) (Secret, error) {
	r, err := t.call("DELETE", "/secrets/"+url.PathEscape(key)+"/value", nil, "", nil)
	if err != nil {
		return Secret{}, err
	}
	var s Secret
	return s, decoded(r, "Removing the value of secret "+key, &s)
}
