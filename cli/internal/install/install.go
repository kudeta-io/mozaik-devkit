// Package install installs the Mozaik authoring kit into a workspace: skills, reference
// docs, schemas and the agent instructions block, for Claude Code (`mozaik kit install`)
// and for the Studio workspace (which runs this CLI).
//
// Installed kits are immutable folders under .mozaik-authoring/, named by the contracts and
// documentation identities. Skills a person edited are never overwritten silently.
package install

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
)

// Profile says where an authoring client reads its skills and instructions. The web Studio
// copy is private and disposable, so it links the kit by absolute path; a Claude Code
// project is a shared repository, so its links stay relative to its root.
type Profile struct {
	Skills, Instructions, Marker string
	Relative                     bool
}

var Profiles = map[string]Profile{
	"connected-web-opencode": {".agents/skills", "AGENTS.md", "mozaik-connected-authoring", false},
	"claude-code":            {".claude/skills", "CLAUDE.md", "mozaik-claude-code-authoring", true},
}

// MCPServer is the tenant's admin authoring endpoint written to .mcp.json.
type MCPServer struct {
	URL, Tenant, ClientID string
	CallbackPort          int
}

func claudeCodeInstructions(kit, identity string) string {
	return fmt.Sprintf(`# Mozaik authoring

Authoring profile: claude-code-admin-mcp. This repository holds tenant configuration
packages, not platform source.
Read %[1]s/authoring/fundamentals.md and .claude/skills/mozaik/SKILL.md.
Reference kit: %[1]s (Contracts %[2]s). Read the manifests and relevant
schemas before editing. Run `+"`mozaik validate`"+` before and after edits: a local check of
structure and schemas, then the tenant's validation once a tenant is connected. Neither
is live review or activation.
For the tenant use the CLI, signed in once with `+"`mozaik tenant login`"+`: `+"`mozaik status`"+`
tells whether this checkout is the active version, a stored one or changed (with the
files changed since the active version); `+"`mozaik validate`"+` also validates on the
tenant; `+"`mozaik push`"+` stores the checkout as a new inactive version. Never send a
package as base64 through the MCP tools.
The `+"`mozaik`"+` MCP server, when configured, is the tenant's admin authoring endpoint:
sign in through /mcp when it reports that it needs authentication, and follow
%[1]s/authoring/docs/how-to/admin-cycle.md. Pushing, activating, starting cases and
completing tasks change the tenant: do them only when the user asks for that tenant.
After an uncertain response read state before retrying; never retry a mutation with
a new requestId. Do not change reference kits, skills or tests to make checks pass.
Preserve tenant instructions. Report static, readiness, behavioral and activation
evidence separately.
`, kit, identity[:12])
}

func connectedInstructions(kit string) string {
	return fmt.Sprintf(`# Connected Studio workspace

This is a private draft copy. Authoring profile: connected-web-opencode.
Read .agents/skills/mozaik/SKILL.md and %[1]s/authoring/docs/how-to/authoring-environments.md.
Reference kit: %[1]s. Read the manifests and relevant schemas before editing.
Use native file tools. In Build mode run mozaik-validate before/after edits.
Plan discusses changes and may keep .opencode/plans notes; it cannot edit package
files or run shell validation. Studio UI owns Save draft, Validate and Activate.
Use authoring_environment_read, authoring_contract_read, workflow_actions_read
and agent_tools_read to distinguish installed kit, deployed support and permissions.
Compare contract identities. Local schema support does not prove deployed support.
Tools of other environments (the mozaik CLI, studio_*) are not available in this profile.
Do not change reference kits, skills or tests to make checks pass. Preserve tenant
instructions. Report static, readiness, behavioral and activation evidence separately.
`, kit)
}

// The block older Studio workspaces carried before it had markers.
func legacyInstructions(oldKit string) string {
	return fmt.Sprintf(`
# Connected Studio workspace

This is a private draft copy. Read the package and selected module manifests.
Read .agents/skills/mozaik/SKILL.md and the relevant focused skills before editing.
Reference kit: %s. Full package source is available in this workspace.
Use normal file tools and scripts. Run mozaik-validate before and after changes.
Do not change authoring references or tests to make validation pass.
The Studio UI owns saving, live review and activation; you have no runtime credentials.
Static validation does not prove live compatibility. Ask the user to use Validate
and review findings in Studio. Never claim activation from local edits.
`, oldKit)
}

var (
	identityPattern  = regexp.MustCompile(`^[a-f0-9]{64}$`)
	directoryPattern = regexp.MustCompile(`^[a-f0-9]{64}(?:-[a-f0-9]{16})?$`)
	referencePattern = regexp.MustCompile(`\.mozaik-authoring/([a-f0-9]{64}(?:-[a-f0-9]{16})?)`)
)

type installer struct{ root string }

// owned refuses a managed path outside the workspace or through a link.
func (in installer) owned(rel string) (string, error) {
	target := filepath.Join(in.root, filepath.FromSlash(rel))
	r, err := filepath.Rel(in.root, target)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", errors.New("managed authoring path outside the workspace: " + rel)
	}
	for p := target; p != in.root && len(p) > len(in.root); p = filepath.Dir(p) {
		if info, err := os.Lstat(p); err == nil && info.Mode()&fs.ModeSymlink != 0 {
			return "", errors.New("symlink in managed authoring path: " + p)
		}
	}
	return target, nil
}

// retiredSkills lists the installed copies of skill files the previous kit shipped and the
// staged kit does not. It refuses when one differs from the previous kit's copy.
func (in installer) retiredSkills(previous string, staged map[string][]byte, skills string) ([]string, error) {
	if previous == "" {
		return nil, nil
	}
	oldSkills, err := in.owned(".mozaik-authoring/" + previous + "/authoring/skills")
	if err != nil {
		return nil, err
	}
	var retired []string
	err = filepath.WalkDir(oldSkills, func(path string, entry fs.DirEntry, err error) error {
		if errors.Is(err, os.ErrNotExist) && path == oldSkills {
			return filepath.SkipDir
		}
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(oldSkills, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(relative)
		if _, kept := staged["authoring/skills/"+name]; kept {
			return nil
		}
		installed, err := in.owned(skills + "/" + name)
		if err != nil {
			return err
		}
		current, exists, err := readIfExists(installed)
		if err != nil || !exists {
			return err
		}
		old, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(current, old) {
			return errors.New("retired managed skill was edited; reconcile before refreshing: " + installed)
		}
		retired = append(retired, installed)
		return nil
	})
	return retired, err
}

func readIfExists(p string) ([]byte, bool, error) {
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	return data, err == nil, err
}

// Install installs a kit from its files: contracts.json, schema/, runtime/sdk/ and mcp/ from the
// contracts, authoring.json and authoring/ (skill and docs) from the documentation.
// It returns the contracts identity.
func Install(files map[string][]byte, root, profileName string, server *MCPServer) (string, error) {
	settings, ok := Profiles[profileName]
	if !ok {
		return "", errors.New("unknown authoring profile: " + profileName)
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	in := installer{root}
	var descriptor struct {
		ContentSha256 string          `json:"contentSha256"`
		Kit           json.RawMessage `json:"kit"`
	}
	if err := json.Unmarshal(files["contracts.json"], &descriptor); err != nil {
		return "", errors.New("invalid authoring bundle: contracts.json")
	}
	identity := descriptor.ContentSha256
	if !identityPattern.MatchString(identity) {
		return "", errors.New("invalid authoring bundle identity")
	}
	docsIdentity := ""
	if data, ok := files["authoring.json"]; ok {
		var docs struct {
			ContentSha256 string `json:"contentSha256"`
		}
		if json.Unmarshal(data, &docs) != nil || !identityPattern.MatchString(docs.ContentSha256) {
			return "", errors.New("invalid authoring documentation identity")
		}
		docsIdentity = docs.ContentSha256
	}
	// Each kit directory is immutable, so it is named by both identities: a documentation
	// update under the same contracts gets its own directory.
	directory := identity
	if docsIdentity != "" {
		directory += "-" + docsIdentity[:16]
	}
	kitRel := ".mozaik-authoring/" + directory
	kitPath := filepath.Join(root, ".mozaik-authoring", directory)
	kitReference := kitPath
	if settings.Relative {
		kitReference = kitRel
	}
	instructions, err := in.owned(settings.Instructions)
	if err != nil {
		return "", err
	}
	originalBytes, _, err := readIfExists(instructions)
	if err != nil {
		return "", err
	}
	original := string(originalBytes)
	currentFile, err := in.owned(".mozaik-authoring/current.json")
	if err != nil {
		return "", err
	}
	previous := ""
	if data, exists, err := readIfExists(currentFile); err != nil {
		return "", err
	} else if exists {
		var recorded map[string]any
		if json.Unmarshal(data, &recorded) != nil {
			return "", errors.New("invalid .mozaik-authoring/current.json")
		}
		if d, ok := recorded["directory"].(string); ok {
			previous = d
		} else if c, ok := recorded["contentSha256"].(string); ok {
			previous = c
		}
		if previous == "" || !directoryPattern.MatchString(previous) {
			return "", errors.New("invalid previous authoring bundle identity")
		}
	} else if m := referencePattern.FindStringSubmatch(original); m != nil {
		previous = m[1]
	}
	previousOr := previous
	if previousOr == "" {
		previousOr = "missing"
	}

	staged := map[string][]byte{}
	placeholder := []byte("{{KIT}}")
	replacement := []byte(kitReference + "/authoring")
	for name, content := range files {
		if strings.HasPrefix(name, "authoring/") || strings.HasPrefix(name, "schema/") || strings.HasPrefix(name, "runtime/sdk/") || strings.HasPrefix(name, "mcp/") {
			if strings.Contains(name, "\\") || hasDotDot(name) {
				return "", errors.New("unsafe authoring bundle path")
			}
			staged[name] = bytes.ReplaceAll(content, placeholder, replacement)
		}
	}
	staged["contracts.json"] = files["contracts.json"]
	if data, ok := files["authoring.json"]; ok {
		staged["authoring.json"] = data
	}
	names := make([]string, 0, len(staged))
	for n := range staged {
		names = append(names, n)
	}
	sort.Strings(names)

	// Preflight every managed skill before changing anything. Custom edits require
	// reconciliation, never silent replacement during a kit upgrade.
	for _, name := range names {
		skill, isSkill := strings.CutPrefix(name, "authoring/skills/")
		if !isSkill {
			continue
		}
		target, err := in.owned(settings.Skills + "/" + skill)
		if err != nil {
			return "", err
		}
		current, exists, err := readIfExists(target)
		if err != nil {
			return "", err
		}
		if exists && !bytes.Equal(current, staged[name]) {
			oldPath, err := in.owned(".mozaik-authoring/" + previousOr + "/" + name)
			if err != nil {
				return "", err
			}
			old, oldExists, err := readIfExists(oldPath)
			if err != nil {
				return "", err
			}
			if !oldExists || !bytes.Equal(current, old) {
				return "", errors.New("managed skill was edited; reconcile before refreshing: " + target)
			}
		}
	}
	// Skills the previous kit installed and this one no longer ships are removed, so an agent
	// cannot load retired guidance; an edited one is reconciled by a person first.
	retired, err := in.retiredSkills(previous, staged, settings.Skills)
	if err != nil {
		return "", err
	}
	start := "<!-- " + settings.Marker + ":start -->"
	end := "<!-- " + settings.Marker + ":end -->"
	if before, remaining, found := strings.Cut(original, start); found {
		_, after, complete := strings.Cut(remaining, end)
		if !complete {
			return "", errors.New("incomplete generated authoring instructions")
		}
		original = before + after
	} else if profileName == "connected-web-opencode" && strings.Contains(original, "# Connected Studio workspace") {
		legacy := legacyInstructions(filepath.Join(root, ".mozaik-authoring", previousOr))
		if !strings.Contains(original, legacy) {
			return "", errors.New("legacy generated instructions were edited; reconcile before refreshing")
		}
		original = strings.Replace(original, legacy, "", 1)
	}
	for _, name := range names {
		target, err := in.owned(kitRel + "/" + name)
		if err != nil {
			return "", err
		}
		if current, exists, err := readIfExists(target); err != nil {
			return "", err
		} else if exists && !bytes.Equal(current, staged[name]) {
			return "", errors.New("immutable authoring kit content differs: " + target)
		}
	}
	for _, name := range names {
		target, _ := in.owned(kitRel + "/" + name)
		if err := write(target, staged[name]); err != nil {
			return "", err
		}
		if skill, isSkill := strings.CutPrefix(name, "authoring/skills/"); isSkill {
			installed, err := in.owned(settings.Skills + "/" + skill)
			if err != nil {
				return "", err
			}
			if err := write(installed, staged[name]); err != nil {
				return "", err
			}
		}
	}
	skillsRoot, err := in.owned(settings.Skills)
	if err != nil {
		return "", err
	}
	for _, installed := range retired {
		if err := os.Remove(installed); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		// Drop the skill's folders once they are empty; a person's own files keep them.
		for dir := filepath.Dir(installed); strings.HasPrefix(dir, skillsRoot+string(filepath.Separator)); dir = filepath.Dir(dir) {
			if os.Remove(dir) != nil {
				break
			}
		}
	}
	var kitValue any
	if len(descriptor.Kit) > 0 {
		if kitValue, err = ojson.Parse(descriptor.Kit); err != nil {
			return "", err
		}
	}
	var authoring any
	if docsIdentity != "" {
		authoring = docsIdentity
	}
	current, err := ojson.Indented(ojson.O("contentSha256", identity, "authoringSha256", authoring,
		"directory", directory, "kit", kitValue))
	if err != nil {
		return "", err
	}
	if err := write(currentFile, current); err != nil {
		return "", err
	}
	if profileName == "claude-code" {
		text := ""
		if strings.TrimSpace(original) != "" {
			text = strings.TrimRight(original, " \t\r\n") + "\n\n"
		}
		text += start + "\n" + claudeCodeInstructions(kitReference, identity) + end + "\n"
		if err := write(instructions, []byte(text)); err != nil {
			return "", err
		}
		if server != nil {
			if err := WriteMCPServer(root, *server); err != nil {
				return "", err
			}
		}
		return identity, nil
	}
	text := strings.TrimRight(original, " \t\r\n") + "\n\n" + start + "\n" + connectedInstructions(kitPath) + end + "\n"
	return identity, write(instructions, []byte(text))
}

func hasDotDot(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}

func write(target string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}

// WriteMCPServer adds or replaces only the mozaik entry; other servers are the user's.
func WriteMCPServer(root string, server MCPServer) error {
	p := filepath.Join(root, ".mcp.json")
	if info, err := os.Lstat(p); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		return errors.New("symlink in managed authoring path: " + p)
	}
	config := ojson.NewObject()
	if data, exists, err := readIfExists(p); err != nil {
		return err
	} else if exists {
		if config, err = ojson.ParseObject(data); err != nil {
			return fmt.Errorf(".mcp.json: %w", err)
		}
	}
	servers, err := config.Ensure("mcpServers")
	if err != nil {
		return fmt.Errorf(".mcp.json: %w", err)
	}
	clientID, port := server.ClientID, server.CallbackPort
	if clientID == "" {
		clientID = "mozaik-authoring"
	}
	if port == 0 {
		port = 39177
	}
	servers.Set("mozaik", ojson.O(
		"type", "http",
		"url", server.URL,
		"headers", ojson.O("X-Tenant-Id", server.Tenant),
		"oauth", ojson.O("clientId", clientID, "callbackPort", port),
	))
	data, err := ojson.Indented(config)
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

// Bundle reads a contracts bundle: a released jar or zip, or an unpacked folder.
func Bundle(source string) (map[string][]byte, error) {
	info, err := os.Stat(source)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	if info.IsDir() {
		err := filepath.WalkDir(source, func(p string, d fs.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() {
				return err
			}
			rel, _ := filepath.Rel(source, p)
			data, err := os.ReadFile(p)
			files[filepath.ToSlash(rel)] = data
			return err
		})
		return files, err
	}
	z, err := zip.OpenReader(source)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, "/") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, 256<<20))
		rc.Close()
		if err != nil {
			return nil, err
		}
		files[f.Name] = data
	}
	return files, nil
}

// FromBundles merges a contracts bundle with its documentation, authoring.zip: the given
// one, else the one beside the bundle or one folder up. Older bundles carried the
// documentation inside; then those entries are used.
func FromBundles(contracts, authoring string) (map[string][]byte, error) {
	files, err := Bundle(contracts)
	if err != nil {
		return nil, err
	}
	if authoring == "" {
		for _, candidate := range []string{
			filepath.Join(filepath.Dir(contracts), "authoring.zip"),
			filepath.Join(filepath.Dir(filepath.Dir(contracts)), "authoring.zip"),
		} {
			if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
				authoring = candidate
				break
			}
		}
	}
	if authoring == "" {
		return files, nil
	}
	docs, err := Bundle(authoring)
	if err != nil {
		return nil, err
	}
	for n := range files {
		if strings.HasPrefix(n, "authoring/") {
			delete(files, n)
		}
	}
	for n, d := range docs {
		if strings.HasPrefix(n, "authoring/") {
			files[n] = d
		}
	}
	files["authoring.json"] = docs["authoring.json"]
	return files, nil
}
