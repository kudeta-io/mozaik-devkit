package main

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

// secretTenant keeps the values it was sent, so a test can check what reached the tenant.
type secretTenant struct {
	*datasetTenant
	values  map[string]string
	unsets  int
	updated string
}

func (s *secretTenant) SecretList() ([]tenant.Secret, error) {
	list := []tenant.Secret{
		{Key: "bi.crm-password", Name: "CRM reader password", Required: true},
		{Key: "staff-chat.webhook-key", Name: "Webhook key"},
	}
	for i := range list {
		if _, ok := s.values[list[i].Key]; ok {
			list[i].Configured, list[i].ValueUpdatedAt = true, &s.updated
		}
	}
	return list, nil
}
func (s *secretTenant) SecretSet(key, value string) (tenant.Secret, error) {
	s.values[key] = value
	return tenant.Secret{Key: key, Configured: true}, nil
}
func (s *secretTenant) SecretUnset(key string) (tenant.Secret, error) {
	s.unsets++
	delete(s.values, key)
	return tenant.Secret{Key: key}, nil
}

func secretHarness(t *testing.T) (app, *strings.Builder, *secretTenant) {
	a, out, d := datasetHarness(t)
	s := &secretTenant{datasetTenant: d, values: map[string]string{}, updated: "2026-11-29T10:00:00Z"}
	a.tenant = func(string, string) tenant.Activator { return s }
	a.hidden = func() (string, error) { return "", errors.New("no prompt in this test") }
	return a, out, s
}

func TestSecretSetReadsTheValueFromAFileOrStandardInputNeverPrintingIt(t *testing.T) {
	a, out, s := secretHarness(t)
	os.WriteFile("pw.txt", []byte("s3cret value\n"), 0o600)
	if err := a.run([]string{"secret", "set", "bi.crm-password", "--from-file", "pw.txt"}); err != nil {
		t.Fatal(err)
	}
	if s.values["bi.crm-password"] != "s3cret value" {
		t.Fatalf("%q", s.values["bi.crm-password"])
	}
	// Already set: a script must say so.
	a.in = strings.NewReader("other\r\n")
	if err := a.run([]string{"secret", "set", "bi.crm-password"}); err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Fatal(err)
	}
	if err := a.run([]string{"secret", "set", "bi.crm-password", "--yes"}); err != nil {
		t.Fatal(err)
	}
	if s.values["bi.crm-password"] != "other" {
		t.Fatalf("%q", s.values["bi.crm-password"])
	}
	if strings.Contains(out.String(), "s3cret") || strings.Contains(out.String(), "other") {
		t.Fatal("printed the value:", out.String())
	}
	if !strings.Contains(out.String(), "bi.crm-password: value set") {
		t.Fatal(out.String())
	}
}

func TestSecretSetRefusesAValueOnTheCommandLineAnUnknownKeyAndAnEmptyValue(t *testing.T) {
	a, _, s := secretHarness(t)
	if err := a.run([]string{"secret", "set", "bi.crm-password", "hunter2"}); err == nil || !strings.Contains(err.Error(), "never an argument") {
		t.Fatal(err)
	}
	a.in = strings.NewReader("x")
	if err := a.run([]string{"secret", "set", "bi.unknown"}); err == nil || !strings.Contains(err.Error(), "declares no secret bi.unknown") {
		t.Fatal(err)
	}
	a.in = strings.NewReader(" \n")
	if err := a.run([]string{"secret", "set", "bi.crm-password"}); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatal(err)
	}
	if len(s.values) != 0 {
		t.Fatal(s.values)
	}
}

func TestSecretSetInATerminalAsksTwiceWithoutShowingIt(t *testing.T) {
	a, _, s := secretHarness(t)
	a.interactive = true
	typed := []string{"first", "second"}
	a.hidden = func() (string, error) { v := typed[0]; typed = typed[1:]; return v, nil }
	if err := a.run([]string{"secret", "set", "bi.crm-password"}); err == nil || !strings.Contains(err.Error(), "differ") || len(s.values) != 0 {
		t.Fatal(err, s.values)
	}
	typed = []string{"same", "same"}
	if err := a.run([]string{"secret", "set", "bi.crm-password"}); err != nil || s.values["bi.crm-password"] != "same" {
		t.Fatal(err, s.values)
	}
}

func TestSecretListAndUnset(t *testing.T) {
	a, out, s := secretHarness(t)
	s.values["bi.crm-password"] = "v"
	if err := a.run([]string{"secret", "list"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "bi.crm-password") || !strings.Contains(out.String(), "set 2026-11-29T10:00:00Z  required") ||
		!strings.Contains(out.String(), "not set") || strings.Contains(out.String(), " v\n") {
		t.Fatal(out.String())
	}
	if err := a.run([]string{"secret", "unset", "bi.crm-password"}); err == nil || !strings.Contains(err.Error(), "--yes") || s.unsets != 0 {
		t.Fatal(err)
	}
	if err := a.run([]string{"secret", "unset", "bi.crm-password", "--yes"}); err != nil || s.unsets != 1 {
		t.Fatal(err)
	}
	if err := a.run([]string{"secret", "unset", "bi.crm-password"}); err != nil || !strings.Contains(out.String(), "no value to remove") {
		t.Fatal(err, out.String())
	}
}

// versionedTenant records which stored version the secret commands addressed.
type versionedTenant struct {
	*secretTenant
	version string
}

func (v *versionedTenant) ForConfiguration(id string) tenant.Secrets {
	v.version = id
	return v.secretTenant
}

func TestSecretCommandsCanActOnAStoredVersionBeforeItIsActive(t *testing.T) {
	a, _, s := secretHarness(t)
	v := &versionedTenant{secretTenant: s}
	a.tenant = func(string, string) tenant.Activator { return v }
	if err := a.run([]string{"secret", "set", "bi.crm-password", "--from-file", "pw.txt", "--version", "cfg-2"}); err == nil {
		t.Fatal("a missing file was accepted")
	}
	os.WriteFile("pw.txt", []byte("v"), 0o600)
	if err := a.run([]string{"secret", "set", "bi.crm-password", "--from-file", "pw.txt", "--version", "cfg-2"}); err != nil || v.version != "cfg-2" || s.values["bi.crm-password"] != "v" {
		t.Fatal(err, v.version, s.values)
	}
}
