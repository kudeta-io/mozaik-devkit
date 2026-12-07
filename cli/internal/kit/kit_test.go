package kit

import (
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func devkit() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "../../..")
}

// Installed, the docs and the skill must reach every page, example and schema they link inside
// the kit folder: authoring/... beside schema/... and runtime/sdk/....
func TestEveryInstalledLinkResolvesInsideTheKit(t *testing.T) {
	k, err := FromDir(devkit())
	if err != nil {
		t.Fatal(err)
	}
	docs, err := k.DocumentationFiles()
	if err != nil {
		t.Fatal(err)
	}
	schemas, err := k.Schemas()
	if err != nil {
		t.Fatal(err)
	}
	present := map[string]bool{}
	for name := range docs {
		for dir := name; dir != "." && dir != "/"; dir = path.Dir(dir) {
			present[dir] = true
		}
	}
	for name := range schemas {
		present["schema/"+name] = true
	}
	sdk, err := k.SDK()
	if err != nil {
		t.Fatal(err)
	}
	if len(sdk["runtime/sdk/mozaik-app-sdk.d.ts"]) == 0 || len(sdk["runtime/sdk/mozaik-app-bridge.schema.json"]) == 0 {
		t.Fatal("the kit ships the SDK's types and bridge schema")
	}
	if len(sdk["runtime/sdk/mozaik-app-sdk.js"]) == 0 {
		t.Fatal("the kit ships no Mozaik app SDK")
	}
	for name := range sdk {
		present[name] = true
	}
	link := regexp.MustCompile(`\]\(([^)\s#]+)`)
	fence := regexp.MustCompile("(?ms)^```.*?^```")
	checked := 0
	for name, data := range docs {
		if !strings.HasSuffix(name, ".md") {
			continue
		}
		text := fence.ReplaceAllString(string(data), "")
		for _, m := range link.FindAllStringSubmatch(text, -1) {
			target := strings.Replace(m[1], "{{KIT}}", "authoring", 1)
			if strings.Contains(target, ":") {
				continue
			}
			resolved := target
			if !strings.HasPrefix(target, "authoring/") {
				resolved = path.Join(path.Dir(name), target)
			}
			checked++
			if !present[resolved] {
				t.Errorf("%s: %s does not resolve in the kit (%s)", name, m[1], resolved)
			}
		}
	}
	if checked < 300 {
		t.Fatalf("only %d links checked", checked)
	}
}
