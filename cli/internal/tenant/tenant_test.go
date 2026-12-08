package tenant

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/pkg"
)

func archive(files map[string]string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, body := range files {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	z.Close()
	return b.Bytes()
}

type fake struct {
	list          []Entry
	built, stored []byte
	pushed        []string
	downloads     int
}

func (f *fake) Create([]byte) (Entry, error) {
	f.pushed = append(f.pushed, "create")
	return Entry{Configuration: Configuration{ID: "created", Key: "demo", VersionLabel: "1.0.0", PackageContentHash: "local-hash"},
		Revision: "1", ActiveConfigurationID: "starter"}, nil
}

func (f *fake) Configurations() ([]Entry, error)    { return f.list, nil }
func (f *fake) Validate([]byte) (Validation, error) { return Validation{Valid: true}, nil }
func (f *fake) Download(string) ([]byte, error)     { f.downloads++; return f.stored, nil }
func (f *fake) Export([]byte) ([]byte, string, *Validation, error) {
	return f.built, "local-hash", nil, nil
}
func (f *fake) Push(id string, revision json.Number, _ []byte) (Entry, error) {
	f.pushed = append(f.pushed, id+"@"+revision.String())
	return Entry{Configuration: Configuration{ID: "new", VersionLabel: "2.0.0", PackageContentHash: "local-hash"},
		Revision: "1", ActiveConfigurationID: "active"}, nil
}

func entry(id, hash string, revision string) Entry {
	return Entry{Configuration: Configuration{ID: id, PackageContentHash: hash, VersionLabel: "1.0.0"},
		Revision: json.Number(revision), ActiveConfigurationID: "active"}
}

func TestStatusTellsActiveStoredAndChangedApart(t *testing.T) {
	built := archive(map[string]string{"package-manifest.json": `{"a": 1, "b": 2}`, "m/x.json": "{}"})
	stored := archive(map[string]string{"package-manifest.json": `{"b":2,"a":1}`, "m/y.json": "{}", "m/x.json": `{"k":1}`})
	r, _ := Status(&fake{list: []Entry{entry("active", "local-hash", "3")}, built: built}, nil)
	if r.String("state") != "ACTIVE" || r.Values["sinceActive"] != nil {
		t.Fatal(r)
	}
	r, _ = Status(&fake{list: []Entry{entry("active", "other", "3"), entry("old", "local-hash", "3")}, built: built, stored: stored}, nil)
	if r.String("state") != "STORED" || r.Values["matches"].([]any)[0].(interface{ String(string) string }).String("id") != "old" {
		t.Fatal(r)
	}
	// A stored candidate still says how it differs from what runs now.
	if d := r.Values["sinceActive"].(pkg.Difference); !reflect.DeepEqual(d.Changed, []string{"m/x.json"}) {
		t.Fatal(d)
	}
	r, _ = Status(&fake{list: []Entry{entry("active", "other", "3")}, built: built, stored: stored}, nil)
	// Reformatted JSON is not a change; a different value is.
	want := pkg.Difference{Added: []string{}, Removed: []string{"m/y.json"}, Changed: []string{"m/x.json"},
		Fields: map[string][]string{"m/x.json": {"/k"}}}
	if r.String("state") != "CHANGED" || !reflect.DeepEqual(r.Values["sinceActive"], want) {
		t.Fatal(r.Values["sinceActive"])
	}
}

func TestPushUsesTheActiveRevisionAndNeverActivates(t *testing.T) {
	f := &fake{list: []Entry{entry("active", "other", "7")}, built: []byte("pkg")}
	r, err := Push(f, nil, "")
	if err != nil || !reflect.DeepEqual(f.pushed, []string{"active@7"}) || r.String("state") != "PUSHED" ||
		r.String("configurationId") != "new" || r.Values["activated"] != false {
		t.Fatal(r, err, f.pushed)
	}
}

func TestIdenticalContentIsNotPushedTwice(t *testing.T) {
	f := &fake{list: []Entry{entry("active", "other", "3"), entry("old", "local-hash", "3")}, built: []byte("pkg")}
	r, _ := Push(f, nil, "")
	if r.String("state") != "ALREADY_STORED" || r.String("configurationId") != "old" || len(f.pushed) != 0 {
		t.Fatal(r)
	}
}

func TestConnectionRequiresHTTPSAndATenantID(t *testing.T) {
	if _, _, err := Connection(nil, "http://api.example/api/v1", strings.Repeat("a", 36)); err == nil {
		t.Fatal("http accepted")
	}
	if _, _, err := Connection(nil, "https://api.example/api/v1", ""); err == nil {
		t.Fatal("no tenant accepted")
	}
	u, id, err := Connection(nil, "https://api.example/api/v1/", strings.Repeat("A", 36))
	if err != nil || u != "https://api.example/api/v1" || id != strings.Repeat("a", 36) {
		t.Fatal(u, id, err)
	}
}

func TestTokensArePrivateAndRefreshedBeforeExpiry(t *testing.T) {
	t.Setenv("MOZAIK_CONFIG_HOME", t.TempDir())
	if err := save("https://api", "t", "https://idp/token", ClientID, tokenResponse{AccessToken: "old", RefreshToken: "r", ExpiresIn: "0"}); err != nil {
		t.Fatal(err)
	}
	p, _ := storePath("https://api", "t")
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(p)
		dir, _ := os.Stat(p[:strings.LastIndex(p, string(os.PathSeparator))])
		if info.Mode().Perm() != 0o600 || dir.Mode().Perm() != 0o700 {
			t.Fatal(info.Mode(), dir.Mode())
		}
	}
	var sent []string
	previous := request
	defer func() { request = previous }()
	request = func(method, target string, body []byte, headers map[string]string) (response, error) {
		sent = append(sent, string(body))
		return response{status: 200, body: []byte(`{"access_token":"new","refresh_token":"r2","expires_in":300}`)}, nil
	}
	got, err := accessToken("https://api", "t")
	if err != nil || got != "new" {
		t.Fatal(got, err)
	}
	form, _ := url.ParseQuery(sent[0])
	if form.Get("grant_type") != "refresh_token" || form.Get("refresh_token") != "r" || form.Get("client_id") != ClientID {
		t.Fatal(sent)
	}
	var s saved
	data, _ := os.ReadFile(p)
	json.Unmarshal(data, &s)
	if *s.RefreshToken != "r2" {
		t.Fatal(s)
	}
	// A still valid token is used without a call.
	sent = nil
	if got, _ := accessToken("https://api", "t"); got != "new" || sent != nil {
		t.Fatal(got, sent)
	}
}

// identityProvider answers the sign-in metadata, the token endpoint and /me/tenants; token
// answers the token endpoint and records each form sent to it.
func identityProvider(t *testing.T, token func(form url.Values) response) {
	previous := request
	t.Cleanup(func() { request = previous })
	request = func(method, target string, body []byte, headers map[string]string) (response, error) {
		switch target {
		case "https://api/admin/authoring/mcp/oauth-protected-resource":
			return response{status: 200, body: []byte(`{"authorization_servers":["https://idp/realms/mozaik"]}`)}, nil
		case "https://idp/realms/mozaik/.well-known/openid-configuration":
			return response{status: 200, body: []byte(`{"authorization_endpoint":"https://idp/auth","token_endpoint":"https://idp/token"}`)}, nil
		case "https://idp/token":
			form, _ := url.ParseQuery(string(body))
			return token(form), nil
		case "https://api/me/tenants":
			if headers["Authorization"] != "Bearer a1" {
				return response{status: 401}, nil
			}
			return response{status: 200, body: []byte(`[{"tenantId":"` + strings.Repeat("a", 36) +
				`","tenantKey":"showcase","membershipRole":"TENANT_ADMIN","tenantStatus":"ACTIVE"},` +
				`{"tenantId":"` + strings.Repeat("b", 36) + `","tenantKey":"other","tenantStatus":"ACTIVE"}]`)}, nil
		}
		t.Fatalf("unexpected %s %s", method, target)
		return response{}, nil
	}
}

func TestAPasswordSignInNeedsNoBrowserAndRefreshesThroughItsOwnClient(t *testing.T) {
	t.Setenv("MOZAIK_CONFIG_HOME", t.TempDir())
	var forms []url.Values
	identityProvider(t, func(form url.Values) response {
		forms = append(forms, form)
		return response{status: 200, body: []byte(`{"access_token":"a1","refresh_token":"r1","expires_in":0}`)}
	})
	var out bytes.Buffer
	chosen, err := PasswordLogin("https://api", "showcase", "admin@example.com", "secret", "", &out)
	if err != nil || chosen.ID != strings.Repeat("a", 36) || chosen.Role != "TENANT_ADMIN" {
		t.Fatal(chosen, err)
	}
	if f := forms[0]; f.Get("grant_type") != "password" || f.Get("client_id") != AutomationClientID ||
		f.Get("username") != "admin@example.com" || f.Get("password") != "secret" {
		t.Fatal(f)
	}
	if strings.Contains(out.String(), "secret") {
		t.Fatal(out.String())
	}
	// The saved sign-in refreshes through the client that issued it.
	if _, err := accessToken("https://api", chosen.ID); err != nil {
		t.Fatal(err)
	}
	if f := forms[1]; f.Get("grant_type") != "refresh_token" || f.Get("refresh_token") != "r1" ||
		f.Get("client_id") != AutomationClientID {
		t.Fatal(f)
	}
	// Several tenants and none named: there is nobody to ask.
	if _, err := PasswordLogin("https://api", "", "admin@example.com", "secret", "", &out); err == nil ||
		!strings.Contains(err.Error(), "pass --tenant") {
		t.Fatal(err)
	}
}

func TestARefusedPasswordSignInSaysWhy(t *testing.T) {
	t.Setenv("MOZAIK_CONFIG_HOME", t.TempDir())
	answer := `{"error":"invalid_grant","error_description":"Invalid user credentials"}`
	identityProvider(t, func(url.Values) response { return response{status: 401, body: []byte(answer)} })
	if _, err := PasswordLogin("https://api", "showcase", "admin@example.com", "wrong", "", io.Discard); err == nil ||
		!strings.Contains(err.Error(), "wrong username or password") {
		t.Fatal(err)
	}
	answer = `{"error":"unauthorized_client","error_description":"Client not allowed for direct access grants"}`
	if _, err := PasswordLogin("https://api", "showcase", "admin@example.com", "secret", "mozaik-authoring", io.Discard); err == nil ||
		!strings.Contains(err.Error(), "client mozaik-authoring") {
		t.Fatal(err)
	}
	if _, err := PasswordLogin("https://api", "showcase", "admin@example.com", "", "", io.Discard); err == nil {
		t.Fatal("an empty password was sent")
	}
	if entries, _ := os.ReadDir(os.Getenv("MOZAIK_CONFIG_HOME")); len(entries) != 0 {
		t.Fatal("a refused sign-in saved something")
	}
}

func keyedEntry(id, key, hash, revision string, active bool) Entry {
	e := entry(id, hash, revision)
	e.Configuration.Key = key
	if !active {
		e.ActiveConfigurationID = "starter"
	} else {
		e.ActiveConfigurationID = id
	}
	return e
}

var demoSource = archive(map[string]string{"package-manifest.json": `{"metadata": {"key": "demo", "version": "1.0.0"}}`})

func TestTheFirstPackageWithItsOwnKeyBecomesANewConfiguration(t *testing.T) {
	// A new tenant: only its provisioned starter, which has no stored package.
	starter := keyedEntry("starter", "starter", "", "1", true)
	f := &fake{list: []Entry{starter}, built: []byte("pkg")}
	r, err := Status(f, demoSource)
	if err != nil || r.String("state") != "NEW" || f.downloads != 0 || r.Values["sinceActive"] != nil {
		t.Fatal(r, err, f.downloads)
	}
	r, err = Push(f, demoSource, "")
	if err != nil || !reflect.DeepEqual(f.pushed, []string{"create"}) || r.String("configurationId") != "created" ||
		r.Values["newConfiguration"] != true || r.Values["activated"] != false {
		t.Fatal(r, err, f.pushed)
	}
}

func TestLaterVersionsGoOntoTheConfigurationWithTheSameKey(t *testing.T) {
	starter := keyedEntry("starter", "starter", "", "1", true)
	demo := keyedEntry("demo-1", "demo", "older", "4", false)
	demo.Configuration.VersionLabel = "0.9.0"
	f := &fake{list: []Entry{starter, demo}, built: []byte("pkg")}
	if r, _ := Status(f, demoSource); r.String("state") != "CHANGED" || f.downloads != 0 {
		t.Fatal(r, f.downloads)
	}
	if _, err := Push(f, demoSource, ""); err != nil || !reflect.DeepEqual(f.pushed, []string{"demo-1@4"}) {
		t.Fatal(err, f.pushed)
	}
}

func TestThePackageKeyIsReadFromTheManifest(t *testing.T) {
	if PackageKey(demoSource) != "demo" || PackageKey([]byte("not a zip")) != "" {
		t.Fatal(PackageKey(demoSource))
	}
}

func TestPushOfChangedContentUnderTheStoredVersionAsksForANewVersion(t *testing.T) {
	f := &fake{list: []Entry{entry("active", "other", "7")}, built: []byte("pkg")}
	source := archive(map[string]string{"package-manifest.json": `{"metadata": {"version": "1.0.0"}}`})
	if _, err := Push(f, source, ""); err == nil || !strings.Contains(err.Error(), "raise metadata.version") || len(f.pushed) != 0 {
		t.Fatal(err, f.pushed)
	}
}
