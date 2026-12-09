package check

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// The app sandbox (allow-scripts only, scripts and styles only from the bundle's files,
// connect-src 'none') silently breaks pages written for a browser tab, such as a Claude
// artifact. The tenant accepts such a bundle, so the local check warns about what will not work
// as written, with the fix the Apps page gives. A listed file that is missing, or an app without
// the Mozaik app SDK, cannot work at all and is an error.

const appsPage = " (Apps page, \"The page's environment\")"

type appRule struct {
	pattern *regexp.Regexp
	message string
}

// tag is the start of an element in markup: in an HTML file, or in a string a script inserts.
const tag = `<[a-zA-Z][\w-]*(?:\s[^<>]*?)?\s`

// argument is a call's key argument, followed by the comma or parenthesis that ends it: a string
// literal (group 1) or an identifier (group 2) that names a constant declared in the same file.
const argument = `(?:["'\x60]([^"'\x60$]+)["'\x60]|([A-Za-z_$][\w$]*))\s*[,)]`

var (
	markupRules = []appRule{
		{regexp.MustCompile(`(?i)` + tag + `style\s*=`), "style=\"…\" attributes are ignored: use a class, or set element.style.<property> after inserting the markup"},
		{regexp.MustCompile(`(?i)` + tag + `on[a-z]+\s*=`), "on…= handler attributes do not run: attach the handler with addEventListener"},
		{regexp.MustCompile(`(?i)<style\b`), "<style> blocks are ignored: move the rules to a .css file in the bundle"},
		{regexp.MustCompile(`(?i)target\s*=\s*\\?["']?_blank`), "target=\"_blank\" links are blocked: open the address with the Mozaik app SDK's host.openExternal (its origin listed in permissions.links), or host.navigate inside Mozaik"},
	}
	scriptRules = []appRule{
		{regexp.MustCompile(`\b(?:localStorage|sessionStorage)\b`), "localStorage and sessionStorage throw in the sandbox: use the Mozaik app SDK's storage.get/set"},
		{regexp.MustCompile(`\bwindow\.open\s*\(`), "window.open is blocked: use the Mozaik app SDK's host.openExternal (its origin listed in permissions.links), or host.navigate for /apps, /datasets or /home"},
		{regexp.MustCompile(`(?:^|[^.\w])fetch\s*\(|\b(?:XMLHttpRequest|WebSocket|EventSource)\b`), "the app has no network: read data with the Mozaik app SDK's datasets.query"},
		{regexp.MustCompile(`(?:^|[^.\w])eval\s*\(|\bnew\s+Function\s*\(`), "eval and new Function do not run"},
		{regexp.MustCompile(`\bwindow\.claude\b`), "window.claude is not available: use the Mozaik app SDK (mozaikConnect)"},
		{regexp.MustCompile(`\.download\s*=[^=]`), "files cannot be downloaded from the app frame: hand them over with the Mozaik app SDK's host.download (needs permissions.downloads)"},
	}
	// Calls the bridge refuses unless the app's permissions grant them.
	usesStorage   = regexp.MustCompile(`\bstorage\.(?:get|set)\s*\(`)
	usesDownload  = regexp.MustCompile(`\bhost\.download\s*\(`)
	usesLinks     = regexp.MustCompile(`\bhost\.openExternal\s*\(`)
	usesServices  = regexp.MustCompile(`\bservices\.(?:list|start|run)\s*\(`)
	startsService = regexp.MustCompile(`\bservices\.start\s*\(\s*` + argument)
	usesTasks     = regexp.MustCompile(`\btasks\.(?:list|get|complete|update)\s*\(`)
	updatesTasks  = regexp.MustCompile(`\btasks\.update\s*\(`)
	listsTasks    = regexp.MustCompile(`\btasks\.list\s*\(\s*` + argument)
	runsQuery     = regexp.MustCompile(`\bdatasets\.query\s*\(\s*` + argument + `\s*` + argument)
	// A constant the calls above name instead of a literal: const|let|var NAME = "literal".
	constant    = regexp.MustCompile(`\b(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*["'\x60]([^"'\x60$]+)["'\x60]`)
	definesSDK  = regexp.MustCompile(`\bmozaikConnect\s*=`)
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	script      = regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script\s*>`)
	scriptSrc   = regexp.MustCompile(`(?i)\ssrc\s*=`)
)

// appBundle checks the files of one app definition, which live under apps/<name>/ in the
// module folder.
func (r *run) appBundle(module string, value any) {
	app, _ := value.(map[string]any)
	name, _ := app["name"].(string)
	list, _ := app["files"].([]any)
	if name == "" || len(list) == 0 {
		return
	}
	folder := filepath.Join(module, "apps", filepath.FromSlash(name))
	sdk := false
	for _, item := range list {
		relative, ok := item.(string)
		if !ok || relative == "" || strings.HasPrefix(relative, "/") || strings.Contains(relative, "\\") || hasDotDot(relative) {
			continue // the tenant reports unsafe paths
		}
		file := filepath.Join(folder, filepath.FromSlash(relative))
		data, err := os.ReadFile(file)
		if err != nil {
			r.add(file, "", "", "App file is missing: app "+name+" lists "+relative+" in files")
			continue
		}
		text := string(data)
		switch strings.ToLower(path.Ext(relative)) {
		case ".html":
			text = htmlComment.ReplaceAllStringFunc(text, blank)
			// An inline script does not run at all; its code is not checked further.
			for _, m := range script.FindAllStringSubmatchIndex(text, -1) {
				attributes, body := text[m[2]:m[3]], text[m[4]:m[5]]
				if !scriptSrc.MatchString(attributes) && strings.TrimSpace(body) != "" {
					r.issue(file, text, m[0], "inline <script> does not run: move the code to a .js file in the bundle and load it with <script src>")
				}
			}
			text = script.ReplaceAllStringFunc(text, blank)
			r.rules(file, text, markupRules)
		case ".js", ".mjs":
			if definesSDK.MatchString(text) {
				sdk = true
			}
			if path.Base(relative) == "mozaik-app-sdk.js" {
				continue
			}
			text = stripComments(text)
			r.rules(file, text, markupRules)
			r.rules(file, text, scriptRules)
			r.grants(file, text, app["permissions"])
		}
	}
	if !sdk {
		r.add(folder, "", "", "App "+name+" has no Mozaik app SDK: copy mozaik-app-sdk.js from the kit's runtime/sdk/ into the bundle, list it in files and load it with <script src> (Apps page, \"The Mozaik app SDK\")")
	}
}

const permissionsPage = " (Apps page, \"What an app can do\")"

// grants warns about calls the app's permissions do not grant, which the workspace refuses with
// code "forbidden". A key is checked when it is a string literal or names a constant declared
// with a literal in the same file; a key computed at run time is not.
func (r *run) grants(file, text string, value any) {
	permissions, _ := value.(map[string]any)
	key := keyArguments(text)
	list := func(name string) []string {
		var out []string
		items, _ := permissions[name].([]any)
		for _, item := range items {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	has := func(items []string, want string) bool {
		for _, item := range items {
			if item == want {
				return true
			}
		}
		return false
	}
	seen := map[string]bool{}
	warn := func(at int, message string) {
		if !seen[message] {
			seen[message] = true
			r.issue(file, text, at, message+permissionsPage)
		}
	}
	if loc := usesStorage.FindStringIndex(text); loc != nil && permissions["storage"] != true {
		warn(loc[0], "storage.get/set are refused: set permissions.storage to true")
	}
	if loc := usesDownload.FindStringIndex(text); loc != nil && permissions["downloads"] != true {
		warn(loc[0], "host.download is refused: set permissions.downloads to true")
	}
	if loc := usesLinks.FindStringIndex(text); loc != nil && len(list("links")) == 0 {
		warn(loc[0], "host.openExternal is refused: list the site's origin in permissions.links")
	}
	services, tasks := list("services"), list("tasks")
	if loc := usesServices.FindStringIndex(text); loc != nil && len(services) == 0 {
		warn(loc[0], "services calls are refused: list the service keys in permissions.services")
	}
	for _, m := range startsService.FindAllStringSubmatchIndex(text, -1) {
		if key, ok := key(m, 0); ok && len(services) > 0 && !has(services, key) {
			warn(m[0], "services.start(\""+key+"\") is refused: permissions.services does not list "+key)
		}
	}
	if loc := usesTasks.FindStringIndex(text); loc != nil && len(tasks) == 0 {
		warn(loc[0], "tasks calls are refused: list the task definition keys in permissions.tasks")
	}
	for _, m := range listsTasks.FindAllStringSubmatchIndex(text, -1) {
		if key, ok := key(m, 0); ok && len(tasks) > 0 && !has(tasks, key) {
			warn(m[0], "tasks.list(\""+key+"\") is refused: permissions.tasks does not list "+key)
		}
	}
	if loc := updatesTasks.FindStringIndex(text); loc != nil && len(list("taskUpdates")) == 0 {
		warn(loc[0], "tasks.update is refused: list the task definition keys in permissions.taskUpdates as well as permissions.tasks")
	}
	grants, _ := permissions["datasets"].([]any)
	for _, m := range runsQuery.FindAllStringSubmatchIndex(text, -1) {
		dataset, known := key(m, 0)
		query, alsoKnown := key(m, 1)
		if known && alsoKnown {
			r.queryCalls = append(r.queryCalls, queryCall{file: file, text: text, at: m[0], dataset: dataset, query: query, grants: grants})
		}
	}
}

// queryCall is a datasets.query call with literal keys. It is checked once every dataset is
// read, because a grant may name the dataset by its definition key while the code calls the
// query by the runtime name.
type queryCall struct {
	file, text, dataset, query string
	at                         int
	grants                     []any
}

// collectDataset records a dataset's definition key and runtime name.
func (r *run) collectDataset(value any) {
	d, _ := value.(map[string]any)
	key, _ := d["key"].(string)
	name, _ := d["name"].(string)
	if key != "" && name != "" {
		if r.datasetNames == nil {
			r.datasetNames = map[string]string{}
		}
		r.datasetNames[key] = name
		dataset := Dataset{Key: key, Name: name}
		tables, _ := d["tables"].([]any)
		for _, item := range tables {
			t, _ := item.(map[string]any)
			if table, _ := t["name"].(string); table != "" {
				dataset.Tables = append(dataset.Tables, table)
			}
		}
		r.datasets = append(r.datasets, dataset)
	}
}

// checkQueryCalls warns about datasets.query calls the app's permissions.datasets do not grant.
func (r *run) checkQueryCalls() {
	seen := map[string]bool{}
	for _, c := range r.queryCalls {
		granted := false
		for _, g := range c.grants {
			grant, _ := g.(map[string]any)
			dataset, _ := grant["dataset"].(string)
			if name, ok := r.datasetNames[dataset]; ok {
				dataset = name
			}
			queries, _ := grant["queries"].([]any)
			if dataset == c.dataset {
				for _, q := range queries {
					granted = granted || q == c.query
				}
			}
		}
		message := "datasets.query(\"" + c.dataset + "\", \"" + c.query + "\") is refused: permissions.datasets does not grant " + c.dataset + "." + c.query
		if !granted && !seen[c.file+"\x00"+message] {
			seen[c.file+"\x00"+message] = true
			r.issue(c.file, c.text, c.at, message+permissionsPage)
		}
	}
}

// keyArguments reads the key arguments of a call matched with argument: the argument'th one is
// its literal, or the literal of the constant its identifier names. An identifier declared more
// than once with different literals, or never with one, is not known.
func keyArguments(text string) func(m []int, argument int) (string, bool) {
	constants := map[string]string{}
	ambiguous := map[string]bool{}
	for _, c := range constant.FindAllStringSubmatch(text, -1) {
		if previous, ok := constants[c[1]]; ok && previous != c[2] {
			ambiguous[c[1]] = true
		}
		constants[c[1]] = c[2]
	}
	return func(m []int, argument int) (string, bool) {
		literal, identifier := 2+4*argument, 4+4*argument
		if m[literal] >= 0 {
			return text[m[literal]:m[literal+1]], true
		}
		name := text[m[identifier]:m[identifier+1]]
		value, ok := constants[name]
		return value, ok && !ambiguous[name]
	}
}

// rules warns about the first match of each rule in a file.
func (r *run) rules(file, text string, rules []appRule) {
	for _, rule := range rules {
		if loc := rule.pattern.FindStringIndex(text); loc != nil {
			r.issue(file, text, loc[0], rule.message+appsPage)
		}
	}
}

func (r *run) issue(file, text string, at int, message string) {
	// A match can start on the character before its token (the [^.\w] guards).
	line := strings.Count(text[:at], "\n") + 1
	if at < len(text) && text[at] == '\n' {
		line++
	}
	r.issues = append(r.issues, Issue{File: r.name(file), Message: "line " + strconv.Itoa(line) + ": " + message, Severity: Warning})
}

// blank keeps a match's line breaks, so reported line numbers stay right.
func blank(s string) string { return strings.Repeat("\n", strings.Count(s, "\n")) }

// stripComments blanks // and /* */ comments outside string and template literals, so a
// comment that names localStorage is not reported. Regular expression literals are not
// recognised: a quote inside one can hide what follows it, which only means less is reported.
func stripComments(s string) string {
	out := []byte(s)
	var quote byte
	for i := 0; i < len(out); i++ {
		c := out[i]
		switch {
		case quote != 0:
			if c == '\\' {
				i++
			} else if c == quote || (c == '\n' && quote != '`') {
				quote = 0
			}
		case c == '"' || c == '\'' || c == '`':
			quote = c
		case c == '/' && i+1 < len(out) && out[i+1] == '/':
			for ; i < len(out) && out[i] != '\n'; i++ {
				out[i] = ' '
			}
		case c == '/' && i+1 < len(out) && out[i+1] == '*':
			stop := len(out)
			if end := strings.Index(string(out[i+2:]), "*/"); end >= 0 {
				stop = i + 2 + end + 2
			}
			for ; i < stop; i++ {
				if out[i] != '\n' {
					out[i] = ' '
				}
			}
			i--
		}
	}
	return string(out)
}

func hasDotDot(p string) bool {
	for _, part := range strings.Split(p, "/") {
		if part == ".." || part == "." {
			return true
		}
	}
	return false
}
