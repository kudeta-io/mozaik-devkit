package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/tenant"
)

const secretUsage = `Usage: mozaik secret <command> [options]

The tenant's secrets: the passwords and keys its active configuration declares, such as
the password a dataset feed signs in to a database with. Values are set, never shown.
Tenant owners and administrators only.

  list                         Each declared secret, and whether it has a value
  set KEY [--from-file FILE]   Set the value: from FILE, from standard input, or typed
                               (hidden) in a terminal. Never on the command line.
  unset KEY                    Remove the value

Each takes --version ID to act on a stored version that is not active yet: a version that adds
a required secret cannot be activated until its value is set.

Run mozaik secret <command> --help for a command's options.
`

const versionHelp = "Act on the secrets of this stored version (the configurationId push printed), before it is active"

// maxSecretBytes bounds a value read from a file or standard input.
const maxSecretBytes = 64 << 10

func (a app) secretCommand(args []string, config string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(a.out, secretUsage)
		if len(args) == 0 {
			return usageError{"a secret command is required"}
		}
		return nil
	}
	switch args[0] {
	case "list":
		return a.secretList(args[1:], config)
	case "set":
		return a.secretSet(args[1:], config)
	case "unset":
		return a.secretUnset(args[1:], config)
	}
	return usageError{"unknown secret command " + args[0] + "\n\n" + secretUsage}
}

// secrets connects to the project's tenant: to the active configuration's secrets, or with a
// version id to those of that stored version.
func (a app) secrets(config, version string) (tenant.Secrets, string, error) {
	p, err := a.loadProject(config)
	if err != nil {
		return nil, "", err
	}
	u, t, err := tenant.Connection(p.config.Object("tenant"), "", "")
	if err != nil {
		return nil, "", err
	}
	c := a.tenant(u, t)
	if version != "" {
		scoped, ok := c.(interface{ ForConfiguration(string) tenant.Secrets })
		if !ok {
			return nil, "", errors.New("this tenant client cannot reach a stored version's secrets")
		}
		return scoped.ForConfiguration(version), t, nil
	}
	client, ok := c.(tenant.Secrets)
	if !ok {
		return nil, "", errors.New("this tenant client cannot reach secrets")
	}
	return client, t, nil
}

func (a app) secretList(args []string, config string) error {
	fs := newFlags("secret list", "Usage: mozaik secret list [--json]\n\nList the secrets the active configuration declares, and whether each has a value.", a)
	asJSON := fs.Bool("json", false, "Print the result as JSON")
	version := fs.String("version", "", versionHelp)
	if positional, err := flags(fs, args); err != nil {
		return err
	} else if len(positional) > 0 {
		return usageError{"secret list takes no arguments"}
	}
	client, _, err := a.secrets(config, *version)
	if err != nil {
		return err
	}
	list, err := client.SecretList()
	if err != nil {
		return err
	}
	if *asJSON {
		return a.printJSON(list)
	}
	if len(list) == 0 {
		fmt.Fprintln(a.out, "No secrets: the active configuration declares none")
		return nil
	}
	w := tabwriter.NewWriter(a.out, 0, 0, 2, ' ', 0)
	for _, s := range list {
		state := "not set"
		if s.Configured {
			state = "set"
			if s.ValueUpdatedAt != nil {
				state += " " + *s.ValueUpdatedAt
			}
		}
		need := "optional"
		if s.Required {
			need = "required"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", s.Key, state, need, s.Name)
	}
	return w.Flush()
}

// declared finds the secret KEY among the declared ones.
func declared(client tenant.Secrets, key string) (tenant.Secret, error) {
	list, err := client.SecretList()
	if err != nil {
		return tenant.Secret{}, err
	}
	for _, s := range list {
		if s.Key == key {
			return s, nil
		}
	}
	return tenant.Secret{}, fmt.Errorf("the active configuration declares no secret %s; mozaik secret list shows the declared ones", key)
}

func (a app) secretSet(args []string, config string) error {
	fs := newFlags("secret set", "Usage: mozaik secret set KEY [--from-file FILE] [--yes]\n\nSet the secret's value. It is read from FILE, else from standard input when it is not a\nterminal, else typed twice without being shown. One trailing line break is dropped.", a)
	fromFile := fs.String("from-file", "", "Read the value from this file")
	yes := fs.Bool("yes", false, "Replace a value that is already set without asking")
	version := fs.String("version", "", versionHelp)
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return usageError{"secret set needs KEY (the value is never an argument: use --from-file, standard input or the prompt)"}
	}
	key := positional[0]
	client, tenantID, err := a.secrets(config, *version)
	if err != nil {
		return err
	}
	secret, err := declared(client, key)
	if err != nil {
		return err
	}
	if secret.Configured && !*yes {
		if !a.interactive {
			return fmt.Errorf("%s already has a value; pass --yes to replace it", key)
		}
		if !a.confirm(fmt.Sprintf("%s already has a value on tenant %s. Replace it? [y/N] ", key, tenantID)) {
			return errors.New("nothing changed")
		}
	}
	value, err := a.secretValue(secret, *fromFile)
	if err != nil {
		return err
	}
	done, err := client.SecretSet(key, value)
	if err != nil {
		return err
	}
	if !done.Configured {
		return fmt.Errorf("the tenant did not record a value for %s", key)
	}
	fmt.Fprintf(a.out, "%s: value set\n", key)
	return nil
}

// secretValue reads the value from the file, standard input, or a hidden prompt.
func (a app) secretValue(secret tenant.Secret, file string) (string, error) {
	var data []byte
	var err error
	switch {
	case file != "":
		var f *os.File
		if f, err = os.Open(file); err != nil {
			return "", err
		}
		defer f.Close()
		data, err = io.ReadAll(io.LimitReader(f, maxSecretBytes+1))
	case !a.interactive:
		data, err = io.ReadAll(io.LimitReader(a.in, maxSecretBytes+1))
	default:
		name := secret.Key
		if secret.Name != "" {
			name = secret.Name + " (" + secret.Key + ")"
		}
		fmt.Fprintf(a.err, "Value for %s (not shown): ", name)
		first, err := a.hidden()
		fmt.Fprintln(a.err)
		if err != nil {
			return "", err
		}
		fmt.Fprint(a.err, "Again, to confirm: ")
		second, err := a.hidden()
		fmt.Fprintln(a.err)
		if err != nil {
			return "", err
		}
		if first != second {
			return "", errors.New("the two values differ; nothing changed")
		}
		data = []byte(first)
	}
	if err != nil {
		return "", err
	}
	if len(data) > maxSecretBytes {
		return "", fmt.Errorf("the value is larger than %d KB", maxSecretBytes>>10)
	}
	data = bytes.TrimSuffix(data, []byte("\n"))
	data = bytes.TrimSuffix(data, []byte("\r"))
	if len(bytes.TrimSpace(data)) == 0 {
		return "", errors.New("the value is empty; nothing changed (mozaik secret unset removes a value)")
	}
	return string(data), nil
}

func (a app) secretUnset(args []string, config string) error {
	fs := newFlags("secret unset", "Usage: mozaik secret unset KEY [--yes]\n\nRemove the secret's value. What uses it fails until a value is set again.", a)
	yes := fs.Bool("yes", false, "Remove without asking")
	version := fs.String("version", "", versionHelp)
	positional, err := flags(fs, args)
	if err != nil {
		return err
	}
	if len(positional) != 1 {
		return usageError{"secret unset needs KEY"}
	}
	key := positional[0]
	client, tenantID, err := a.secrets(config, *version)
	if err != nil {
		return err
	}
	secret, err := declared(client, key)
	if err != nil {
		return err
	}
	if !secret.Configured {
		fmt.Fprintf(a.out, "%s: no value to remove\n", key)
		return nil
	}
	if !*yes {
		if !a.interactive {
			return errors.New("removing a value needs a confirmation; run it in a terminal, or pass --yes")
		}
		if !a.confirm(fmt.Sprintf("Remove the value of %s on tenant %s? What uses it fails until it is set again. [y/N] ", key, tenantID)) {
			return errors.New("nothing changed")
		}
	}
	if _, err := client.SecretUnset(key); err != nil {
		return err
	}
	fmt.Fprintf(a.out, "%s: value removed\n", key)
	return nil
}

func (a app) confirm(question string) bool {
	fmt.Fprint(a.out, question)
	answer, _ := bufio.NewReader(a.in).ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}
