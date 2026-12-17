// Package tenant is the CLI's tenant sign-in and package transport.
//
// The user signs in in the browser through the public mozaik-authoring client
// (authorization code with PKCE on a loopback callback), so the CLI never sees a password
// and the tenant API applies that user's own role. Automation (a deploy pipeline) signs a
// user in without a browser through the dedicated mozaik-automation client (the password
// grant): the same user, the same role and tenant membership checks. Packages travel as
// bytes over the existing administration API, not through a coding agent's context.
package tenant

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kudeta-io/mozaik-devkit/cli/internal/ojson"
	"github.com/kudeta-io/mozaik-devkit/cli/internal/pkg"
)

const (
	ClientID     = "mozaik-authoring"
	CallbackPort = 39178
	// AutomationClientID is the identity provider client that allows the password grant,
	// for non-interactive sign-ins only.
	AutomationClientID = "mozaik-automation"
)

// Error is a failure to show the user as is.
type Error struct {
	Message string
	// Maintenance: the tenant refused because it is in configuration maintenance.
	Maintenance bool
	// Status is the HTTP status of a refused call, 0 when there was no response.
	Status int
}

// Transient tells whether err may pass by itself: no response at all, or the tenant API (or the
// gateway in front of it) unavailable for a moment, as while its pods roll.
func Transient(err error) bool {
	var e *Error
	if !errors.As(err, &e) {
		return true
	}
	return !e.Maintenance && (e.Status == 502 || e.Status == 503 || e.Status == 504)
}

// InMaintenance tells whether err is the tenant's refusal while it is in configuration
// maintenance (HTTP 503 TENANT_MAINTENANCE).
func InMaintenance(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.Maintenance
}

func (e *Error) Error() string { return e.Message }

func fail(format string, args ...any) error { return &Error{Message: fmt.Sprintf(format, args...)} }

// ConfigHome is where sign-ins are kept: MOZAIK_CONFIG_HOME, else ~/.config/mozaik on
// macOS and Linux (XDG_CONFIG_HOME when set) and %AppData%\mozaik on Windows.
func ConfigHome() (string, error) {
	if dir := os.Getenv("MOZAIK_CONFIG_HOME"); dir != "" {
		return dir, nil
	}
	if runtime.GOOS == "windows" {
		dir, err := os.UserConfigDir()
		return filepath.Join(dir, "mozaik"), err
	}
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "mozaik"), nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".config", "mozaik"), err
}

func storePath(apiURL, tenant string) (string, error) {
	home, err := ConfigHome()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(strings.TrimRight(apiURL, "/") + "|" + tenant))
	return filepath.Join(home, "tenants", hex.EncodeToString(sum[:])[:16]+".json"), nil
}

// Connection is the tenant this configuration authors for: flags first, then mozaik.json.
func Connection(saved *ojson.Object, apiURL, tenant string) (string, string, error) {
	if saved != nil {
		if apiURL == "" {
			apiURL = saved.String("apiUrl")
		}
		if tenant == "" {
			tenant = saved.String("id")
		}
	}
	apiURL = strings.TrimRight(apiURL, "/")
	tenant = strings.ToLower(tenant)
	if apiURL == "" || tenant == "" {
		return "", "", fail("No tenant connection; run `mozaik tenant login --api-url <tenant API>`")
	}
	if !strings.HasPrefix(apiURL, "https://") {
		return "", "", fail("--api-url must use https")
	}
	if len(tenant) != 36 {
		return "", "", fail("--tenant must be the tenant id (UUID)")
	}
	return apiURL, tenant, nil
}

var client = func() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	cafile := os.Getenv("MOZAIK_CA_FILE")
	if cafile == "" {
		cafile = os.Getenv("SSL_CERT_FILE")
	}
	if cafile != "" {
		if pem, err := os.ReadFile(cafile); err == nil {
			pool := x509.NewCertPool()
			pool.AppendCertsFromPEM(pem)
			transport.TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
		}
	}
	return &http.Client{Transport: transport, Timeout: 300 * time.Second}
}()

type response struct {
	status  int
	headers http.Header
	body    []byte
}

// request is replaced in tests.
var request = func(method, target string, body []byte, headers map[string]string) (response, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, target, reader)
	if err != nil {
		return response{}, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := client.Do(req)
	if err != nil {
		return response{}, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 512<<20))
	return response{res.StatusCode, res.Header, data}, err
}

func decoded(r response, what string, target any) error {
	if r.status == 503 && strings.Contains(string(r.body), "TENANT_MAINTENANCE") {
		return &Error{Message: what + " failed: the tenant is in configuration maintenance. An activation " +
			"is running, or it stopped after it had changed the tenant; `mozaik activate --yes` resumes it " +
			"(it finds the stopped version itself)", Maintenance: true}
	}
	if r.status >= 400 {
		detail := ""
		var parsed map[string]any
		if json.Unmarshal(r.body, &parsed) == nil {
			for _, key := range []string{"message", "debugMessage", "code"} {
				if s, ok := parsed[key].(string); ok && s != "" {
					detail = s
					break
				}
			}
		} else {
			detail = string(r.body[:min(len(r.body), 200)])
		}
		if detail != "" {
			detail = ": " + detail
		}
		return &Error{Message: fmt.Sprintf("%s failed (HTTP %d)%s", what, r.status, detail), Status: r.status}
	}
	if target == nil || len(r.body) == 0 {
		return nil
	}
	if err := json.Unmarshal(r.body, target); err != nil {
		return fail("%s returned an unexpected response", what)
	}
	return nil
}

type oidc struct {
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
}

func discover(apiURL string) (oidc, error) {
	var resource struct {
		AuthorizationServers []string `json:"authorization_servers"`
	}
	var config oidc
	r, err := request("GET", apiURL+"/admin/authoring/mcp/oauth-protected-resource", nil, nil)
	if err != nil {
		return config, err
	}
	if err := decoded(r, "Reading the sign-in metadata", &resource); err != nil {
		return config, err
	}
	if len(resource.AuthorizationServers) == 0 {
		return config, fail("The tenant names no identity provider")
	}
	r, err = request("GET", resource.AuthorizationServers[0]+"/.well-known/openid-configuration", nil, nil)
	if err != nil {
		return config, err
	}
	return config, decoded(r, "Reading the identity provider", &config)
}

func token(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Login signs the user in in the browser and keeps the tokens privately.
// Membership is one tenant the signed-in user belongs to.
type Membership struct {
	ID     string `json:"tenantId"`
	Key    string `json:"tenantKey"`
	Name   string `json:"tenantName"`
	Role   string `json:"membershipRole"`
	Status string `json:"tenantStatus"`
}

// Label names a tenant the way a person recognises it.
func (m Membership) Label() string {
	if m.Name == "" {
		return m.Key
	}
	if strings.EqualFold(m.Name, m.Key) {
		return m.Name
	}
	return m.Name + " (" + m.Key + ")"
}

// Chooser picks one of several tenants: a question in a terminal, an error otherwise.
type Chooser func(tenants []Membership) (Membership, error)

// Login signs the user in and returns the tenant they act on. want is a tenant id or key,
// or "" to take the user's only tenant or let choose pick among several.
func Login(apiURL, want string, openBrowser bool, port int, out io.Writer, choose Chooser) (Membership, error) {
	config, err := discover(apiURL)
	if err != nil {
		return Membership{}, err
	}
	tokens, err := signIn(config, apiURL, openBrowser, port, out)
	if err != nil {
		return Membership{}, err
	}
	return signedIn(apiURL, want, config.TokenEndpoint, ClientID, tokens, out, choose)
}

// PasswordLogin signs a user in without a browser, for automation: the password grant on
// clientID (AutomationClientID unless an environment names another), whose refresh token
// keeps the sign-in alive like a browser sign-in. want names the tenant, or "" for the
// user's only one; there is nobody to ask.
func PasswordLogin(apiURL, want, username, password, clientID string, out io.Writer) (Membership, error) {
	if username == "" || password == "" {
		return Membership{}, fail("A password sign-in needs a username and a password")
	}
	if clientID == "" {
		clientID = AutomationClientID
	}
	config, err := discover(apiURL)
	if err != nil {
		return Membership{}, err
	}
	r, err := request("POST", config.TokenEndpoint, []byte(url.Values{
		"grant_type": {"password"},
		"client_id":  {clientID},
		"username":   {username},
		"password":   {password},
		"scope":      {"openid"},
	}.Encode()), map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if err != nil {
		return Membership{}, err
	}
	if r.status >= 400 {
		var refused struct {
			Error string `json:"error"`
		}
		json.Unmarshal(r.body, &refused)
		switch refused.Error {
		case "invalid_grant":
			return Membership{}, fail("Signing in as %s was refused: wrong username or password, or the account "+
				"needs an action in the browser first (a temporary password, a second factor)", username)
		case "unauthorized_client", "invalid_client":
			return Membership{}, fail("The identity provider does not allow password sign-ins through client %s; "+
				"its environment must enable the automation client (keycloak.automationClient)", clientID)
		}
	}
	var tokens tokenResponse
	if err := decoded(r, "Signing in", &tokens); err != nil {
		return Membership{}, err
	}
	return signedIn(apiURL, want, config.TokenEndpoint, clientID, tokens, out, nil)
}

// signedIn picks the tenant to act on and keeps the sign-in for it.
func signedIn(apiURL, want, endpoint, clientID string, tokens tokenResponse, out io.Writer, choose Chooser) (Membership, error) {
	if tokens.AccessToken == "" {
		return Membership{}, fail("Signing in returned no access token")
	}
	tenants, err := memberships(apiURL, tokens.AccessToken)
	if err != nil {
		return Membership{}, err
	}
	chosen, err := pick(tenants, want, choose)
	if err != nil {
		return Membership{}, err
	}
	if err := save(apiURL, chosen.ID, endpoint, clientID, tokens); err != nil {
		return Membership{}, err
	}
	role := ""
	if chosen.Role != "" {
		role = " as " + chosen.Role
	}
	fmt.Fprintf(out, "Signed in to %s%s (tenant id %s)\n", chosen.Label(), role, chosen.ID)
	if len(tenants) > 1 {
		fmt.Fprintln(out, "You belong to other tenants too: switch with `mozaik tenant login --tenant <key>`")
	}
	return chosen, nil
}

// memberships lists the tenants the signed-in user may act on, by name.
func memberships(apiURL, accessToken string) ([]Membership, error) {
	r, err := request("GET", strings.TrimRight(apiURL, "/")+"/me/tenants", nil,
		map[string]string{"Authorization": "Bearer " + accessToken, "Accept": "application/json"})
	if err != nil {
		return nil, err
	}
	var all []Membership
	if err := decoded(r, "Listing your tenants", &all); err != nil {
		return nil, err
	}
	tenants := make([]Membership, 0, len(all))
	for _, m := range all {
		if m.ID != "" && m.Status != "DEACTIVATED" {
			tenants = append(tenants, m)
		}
	}
	sort.Slice(tenants, func(i, j int) bool {
		return strings.ToLower(tenants[i].Label()) < strings.ToLower(tenants[j].Label())
	})
	return tenants, nil
}

func pick(tenants []Membership, want string, choose Chooser) (Membership, error) {
	if want != "" {
		for _, m := range tenants {
			if strings.EqualFold(m.ID, want) || strings.EqualFold(m.Key, want) {
				return m, nil
			}
		}
		return Membership{}, fail("You are not a member of tenant %q. %s", want, listed(tenants))
	}
	switch len(tenants) {
	case 0:
		return Membership{}, fail("This account belongs to no active tenant; ask a tenant administrator to invite you")
	case 1:
		return tenants[0], nil
	}
	if choose == nil {
		return Membership{}, fail("You belong to %d tenants; pass --tenant with one of them. %s", len(tenants), listed(tenants))
	}
	return choose(tenants)
}

func listed(tenants []Membership) string {
	if len(tenants) == 0 {
		return "You belong to no active tenant."
	}
	names := make([]string, len(tenants))
	for i, m := range tenants {
		names[i] = m.Key
	}
	return "Your tenants: " + strings.Join(names, ", ")
}

func signIn(config oidc, apiURL string, openBrowser bool, port int, out io.Writer) (tokenResponse, error) {
	var none tokenResponse
	verifier := token(48)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	state := token(16)
	redirect := fmt.Sprintf("http://127.0.0.1:%d/callback", port)
	received := make(chan url.Values, 1)
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return none, fail("Cannot listen for the sign-in on 127.0.0.1:%d: %v", port, err)
	}
	server := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.URL.Path == "/callback" && query.Has("state") {
			select {
			case received <- query:
			default:
			}
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("Mozaik sign-in received. You can close this tab."))
	})}
	go server.Serve(listener)
	defer server.Shutdown(context.Background())
	query := url.Values{
		"response_type":         {"code"},
		"client_id":             {ClientID},
		"redirect_uri":          {redirect},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"state":                 {state},
		"scope":                 {"openid"},
		"resource":              {apiURL + "/admin/authoring/mcp"},
	}
	authorize := config.AuthorizationEndpoint + "?" + query.Encode()
	fmt.Fprintln(out, "Sign in to Mozaik in your browser:\n"+authorize)
	if openBrowser {
		Browse(authorize)
	}
	var values url.Values
	select {
	case values = <-received:
	case <-time.After(300 * time.Second):
		return none, fail("Sign-in timed out")
	}
	if values.Get("state") != state || values.Get("code") == "" {
		reason := values.Get("error")
		if reason == "" {
			reason = "state mismatch"
		}
		return none, fail("Sign-in was refused: %s", reason)
	}
	r, err := request("POST", config.TokenEndpoint, []byte(url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {values.Get("code")},
		"redirect_uri":  {redirect},
		"client_id":     {ClientID},
		"code_verifier": {verifier},
	}.Encode()), map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if err != nil {
		return none, err
	}
	var tokens tokenResponse
	if err := decoded(r, "Signing in", &tokens); err != nil {
		return none, err
	}
	if tokens.AccessToken == "" {
		return none, fail("Signing in returned no access token")
	}
	return tokens, nil
}

type tokenResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    json.Number `json:"expires_in"`
}

type saved struct {
	TokenEndpoint string `json:"tokenEndpoint"`
	// ClientID is the client the tokens were issued to, which alone may refresh them;
	// sign-ins saved before it was recorded are mozaik-authoring's.
	ClientID     string  `json:"clientId,omitempty"`
	AccessToken  string  `json:"accessToken"`
	RefreshToken *string `json:"refreshToken"`
	ExpiresAt    float64 `json:"expiresAt"`
}

func now() float64 { return float64(time.Now().UnixNano()) / 1e9 }

func save(apiURL, tenant, endpoint, clientID string, t tokenResponse) error {
	if t.AccessToken == "" {
		return fail("Signing in returned no access token")
	}
	expires := int64(60)
	if t.ExpiresIn != "" {
		if n, err := t.ExpiresIn.Int64(); err == nil {
			expires = n
		}
	}
	var refresh *string
	if t.RefreshToken != "" {
		refresh = &t.RefreshToken
	}
	if clientID == ClientID {
		clientID = ""
	}
	data, err := json.Marshal(saved{endpoint, clientID, t.AccessToken, refresh, now() + float64(expires)})
	if err != nil {
		return err
	}
	p, err := storePath(apiURL, tenant)
	if err != nil {
		return err
	}
	return writePrivate(p, data)
}

// Logout forgets the sign-in.
func Logout(apiURL, tenant string, out io.Writer) error {
	p, err := storePath(apiURL, tenant)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	fmt.Fprintln(out, "Signed out of tenant "+tenant)
	return nil
}

// signIn serializes reading and refreshing the saved sign-in: concurrent calls (parallel uploads)
// would otherwise refresh at once, and a rotated refresh token works only once.
var signInLock sync.Mutex

func accessToken(apiURL, tenant string) (string, error) {
	signInLock.Lock()
	defer signInLock.Unlock()
	p, err := storePath(apiURL, tenant)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return "", fail("Not signed in; run `mozaik tenant login`")
	} else if err != nil {
		return "", err
	}
	var s saved
	if err := json.Unmarshal(data, &s); err != nil {
		return "", fail("The saved sign-in is unreadable; run `mozaik tenant login`")
	}
	if s.ExpiresAt-30 > now() {
		return s.AccessToken, nil
	}
	if s.RefreshToken == nil || *s.RefreshToken == "" {
		return "", fail("Sign-in expired; run `mozaik tenant login`")
	}
	if s.ClientID == "" {
		s.ClientID = ClientID
	}
	r, err := request("POST", s.TokenEndpoint, []byte(url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {*s.RefreshToken},
		"client_id":     {s.ClientID},
	}.Encode()), map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if err != nil {
		return "", err
	}
	var tokens tokenResponse
	if r.status >= 400 || json.Unmarshal(r.body, &tokens) != nil {
		return "", fail("Sign-in expired; run `mozaik tenant login`")
	}
	if err := save(apiURL, tenant, s.TokenEndpoint, s.ClientID, tokens); err != nil {
		return "", err
	}
	return tokens.AccessToken, nil
}

// Client calls one tenant's administration API as the signed-in user.
type Client interface {
	Configurations() ([]Entry, error)
	Validate(source []byte) (Validation, error)
	Export(source []byte) (pkg []byte, hash string, invalid *Validation, err error)
	Push(sourceID string, revision json.Number, pkg []byte) (Entry, error)
	// Create stores a package whose key the tenant has no configuration for yet.
	Create(pkg []byte) (Entry, error)
	Download(configurationID string) ([]byte, error)
}

type Configuration struct {
	ID                 string `json:"id"`
	Key                string `json:"key"`
	VersionLabel       any    `json:"versionLabel"`
	PackageContentHash string `json:"packageContentHash"`
	Status             string `json:"status"`
	// ActivatedAt is set once a version was active; activating it again restores it.
	ActivatedAt string `json:"activatedAt"`
}

type Entry struct {
	Configuration         Configuration `json:"configuration"`
	Revision              json.Number   `json:"revision"`
	ActiveConfigurationID string        `json:"activeConfigurationId"`
}

type Issue struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Path     string `json:"path"`
	Message  string `json:"message"`
}

type Validation struct {
	Valid  bool            `json:"valid"`
	Issues []Issue         `json:"issues"`
	Raw    json.RawMessage `json:"-"`
}

type HTTP struct{ APIURL, Tenant string }

func (t HTTP) call(method, path string, body []byte, contentType string, headers map[string]string) (response, error) {
	token, err := accessToken(t.APIURL, t.Tenant)
	if err != nil {
		return response{}, err
	}
	h := map[string]string{"Authorization": "Bearer " + token, "X-Tenant-Id": t.Tenant}
	for k, v := range headers {
		h[k] = v
	}
	if contentType != "" {
		h["Content-Type"] = contentType
	}
	return request(method, t.APIURL+path, body, h)
}

func (t HTTP) Configurations() ([]Entry, error) {
	r, err := t.call("GET", "/admin/configurations/connected", nil, "", nil)
	if err != nil {
		return nil, err
	}
	var list []Entry
	return list, decoded(r, "Listing configurations", &list)
}

func validation(body []byte) Validation {
	var v Validation
	json.Unmarshal(body, &v)
	v.Raw = body
	return v
}

func (t HTTP) Validate(source []byte) (Validation, error) {
	r, err := t.call("POST", "/admin/authoring/validate-package", source, "application/zip", nil)
	if err != nil {
		return Validation{}, err
	}
	if err := decoded(r, "Server validation", nil); err != nil {
		return Validation{}, err
	}
	return validation(r.body), nil
}

func (t HTTP) Export(source []byte) ([]byte, string, *Validation, error) {
	r, err := t.call("POST", "/admin/authoring/export-package", source, "application/zip", nil)
	if err != nil {
		return nil, "", nil, err
	}
	if r.status == 422 {
		v := validation(r.body)
		return nil, "", &v, nil
	}
	if err := decoded(r, "Building the package", nil); err != nil {
		return nil, "", nil, err
	}
	return r.body, r.headers.Get("X-Package-Hash"), nil, nil
}

func (t HTTP) Push(sourceID string, revision json.Number, pkg []byte) (Entry, error) {
	r, err := t.call("POST", "/admin/configurations/"+url.PathEscape(sourceID)+"/versions", pkg, "application/zip",
		map[string]string{"If-Match": `"` + revision.String() + `"`})
	if err != nil {
		return Entry{}, err
	}
	var e Entry
	return e, decoded(r, "Push", &e)
}

func (t HTTP) Create(pkg []byte) (Entry, error) {
	r, err := t.call("POST", "/admin/configurations/packages", pkg, "application/zip", nil)
	if err != nil {
		return Entry{}, err
	}
	var e Entry
	return e, decoded(r, "Push", &e)
}

// PackageKey is the key a package declares in its manifest, or "" when it cannot be read.
func PackageKey(source []byte) string {
	key, _ := packageIdentity(source)
	return key
}

// packageIdentity reads metadata.key and metadata.version from the package manifest.
func packageIdentity(source []byte) (string, string) {
	z, err := zip.NewReader(bytes.NewReader(source), int64(len(source)))
	if err != nil {
		return "", ""
	}
	for _, f := range z.File {
		if f.Name != "package-manifest.json" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return "", ""
		}
		defer r.Close()
		var manifest struct {
			Metadata struct {
				Key     string `json:"key"`
				Version any    `json:"version"`
			} `json:"metadata"`
		}
		if json.NewDecoder(io.LimitReader(r, 4<<20)).Decode(&manifest) != nil {
			return "", ""
		}
		version := ""
		if manifest.Metadata.Version != nil {
			version = fmt.Sprint(manifest.Metadata.Version)
		}
		return manifest.Metadata.Key, version
	}
	return "", ""
}

// sameKey lists the stored configurations of this package key, the active one first.
func sameKey(list []Entry, key string) []Entry {
	var found []Entry
	if current := active(list); current != nil && current.Configuration.Key == key {
		found = append(found, *current)
	}
	for _, e := range list {
		if e.Configuration.Key == key && e.Configuration.Status != "ARCHIVED" &&
			(len(found) == 0 || found[0].Configuration.ID != e.Configuration.ID) {
			found = append(found, e)
		}
	}
	return found
}

func (t HTTP) Download(configurationID string) ([]byte, error) {
	r, err := t.call("GET", "/admin/configurations/"+url.PathEscape(configurationID)+"/package", nil, "", nil)
	if err != nil {
		return nil, err
	}
	if r.status >= 400 {
		return nil, decoded(r, "Downloading the active package", nil)
	}
	return r.body, nil
}

func active(list []Entry) *Entry {
	if len(list) == 0 {
		return nil
	}
	id := list[0].ActiveConfigurationID
	for i := range list {
		if list[i].Configuration.ID == id {
			return &list[i]
		}
	}
	return nil
}

// Status says whether this checkout is the active version, another stored version, or new.
func Status(c Client, source []byte) (*ojson.Object, error) {
	built, hash, invalid, err := c.Export(source)
	if err != nil {
		return nil, err
	}
	if invalid != nil {
		return invalidResult(invalid), nil
	}
	list, err := c.Configurations()
	if err != nil {
		return nil, err
	}
	current := active(list)
	result := ojson.O("packageHash", hash)
	if current != nil {
		result.Set("active", ojson.O("id", current.Configuration.ID, "versionLabel", current.Configuration.VersionLabel,
			"revision", current.Revision))
	} else {
		result.Set("active", nil)
	}
	var same []any
	for _, e := range list {
		if e.Configuration.PackageContentHash == hash && e.Configuration.Status != "ARCHIVED" {
			same = append(same, ojson.O("id", e.Configuration.ID, "versionLabel", e.Configuration.VersionLabel))
		}
	}
	key := PackageKey(source)
	switch {
	case current != nil && current.Configuration.PackageContentHash == hash:
		result.Set("state", "ACTIVE")
	case len(same) > 0:
		result.Set("state", "STORED").Set("matches", same)
	case key != "" && keyed(list) && len(sameKey(list, key)) == 0:
		// Nothing of this package is on the tenant yet, e.g. a new tenant with its starter.
		result.Set("state", "NEW").Set("note", "the tenant has no configuration with key "+key+
			" yet; `mozaik push` stores it as a new configuration beside the active one, and activating it"+
			" replaces the active configuration (nothing of the active one stays in effect)")
	default:
		result.Set("state", "CHANGED")
	}
	if current != nil && result.String("state") != "ACTIVE" && current.Configuration.PackageContentHash == "" {
		// A provisioned configuration (the starter) has no stored package to compare with.
		result.Set("sinceActive", nil)
		return result, nil
	}
	if current != nil && result.String("state") != "ACTIVE" {
		// What a reviewer asks next: how this checkout differs from what runs now.
		remote, err := c.Download(current.Configuration.ID)
		if err != nil {
			return nil, err
		}
		difference, err := pkg.Compare(built, remote)
		if err != nil {
			return nil, err
		}
		result.Set("sinceActive", difference)
	}
	return result, nil
}

func invalidResult(v *Validation) *ojson.Object {
	var raw any = map[string]any{}
	if parsed, err := ojson.Parse(v.Raw); err == nil {
		raw = parsed
	}
	return ojson.O("state", "INVALID", "validation", raw)
}

// Push stores the checkout as a new version of the active configuration (or sourceID); it
// never activates. Identical content already stored is reported, not pushed again.
func Push(c Client, source []byte, sourceID string) (*ojson.Object, error) {
	built, hash, invalid, err := c.Export(source)
	if err != nil {
		return nil, err
	}
	if invalid != nil {
		return invalidResult(invalid), nil
	}
	list, err := c.Configurations()
	if err != nil {
		return nil, err
	}
	for _, e := range list {
		if e.Configuration.PackageContentHash == hash && e.Configuration.Status != "ARCHIVED" {
			return ojson.O("state", "ALREADY_STORED", "configurationId", e.Configuration.ID,
				"versionLabel", e.Configuration.VersionLabel, "packageHash", hash), nil
		}
	}
	var chosen *Entry
	key := PackageKey(source)
	if sourceID == "" && key != "" && keyed(list) {
		// A new version of the configuration with this package's key, or, when the tenant has
		// none yet, a new configuration.
		found := sameKey(list, key)
		if len(found) == 0 {
			created, err := c.Create(built)
			if err != nil {
				return nil, err
			}
			return pushed(created, true), nil
		}
		chosen = &found[0]
	} else if sourceID != "" {
		for i := range list {
			if list[i].Configuration.ID == sourceID {
				chosen = &list[i]
			}
		}
		if chosen == nil {
			return nil, fail("Configuration %s not found in this tenant", sourceID)
		}
	} else if chosen = active(list); chosen == nil {
		return nil, fail("No source configuration; pass --from <configuration id>")
	}
	if _, version := packageIdentity(source); version != "" && version == fmt.Sprint(chosen.Configuration.VersionLabel) {
		return nil, fail("Version %s of this package is already stored with other content; raise metadata.version in package-manifest.json (for example to the next patch version), or remove it to name versions after their content, and push again", version)
	}
	snapshot, err := c.Push(chosen.Configuration.ID, chosen.Revision, built)
	if err != nil {
		return nil, err
	}
	return pushed(snapshot, false), nil
}

func pushed(snapshot Entry, created bool) *ojson.Object {
	result := ojson.O("state", "PUSHED", "configurationId", snapshot.Configuration.ID,
		"versionLabel", snapshot.Configuration.VersionLabel, "revision", snapshot.Revision,
		"packageHash", snapshot.Configuration.PackageContentHash,
		"activeConfigurationId", snapshot.ActiveConfigurationID, "activated", false)
	if created {
		result.Set("newConfiguration", true)
	}
	return result
}

// keyed is false for a server that does not report configuration keys; push then keeps
// adding versions to the active configuration as before.
func keyed(list []Entry) bool {
	for _, e := range list {
		if e.Configuration.Key != "" {
			return true
		}
	}
	return false
}

// PlanIssue is a blocker or warning of an activation plan.
type PlanIssue struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Path    string `json:"path"`
}

// Review is what the tenant says about activating one stored version now: its current
// snapshot, its validation and the activation plan.
type Review struct {
	Snapshot   Entry      `json:"snapshot"`
	Validation Validation `json:"validation"`
	// PreparedPublication: the tenant kept this version's prepared release, so it can be
	// restored without preparing it again.
	PreparedPublication bool `json:"preparedPublication"`
	Plan                struct {
		ActivationAllowed bool        `json:"activationAllowed"`
		BlockingIssues    []PlanIssue `json:"blockingIssues"`
		Warnings          []PlanIssue `json:"warnings"`
		Actions           []struct {
			Type    string `json:"type"`
			Target  string `json:"target"`
			Summary string `json:"summary"`
		} `json:"actions"`
		ChangeSummary []struct {
			Category     string `json:"category"`
			AddedCount   int    `json:"addedCount"`
			RemovedCount int    `json:"removedCount"`
			ChangedCount int    `json:"changedCount"`
			// The definitions added, removed and changed, by key.
			AddedKeys   []string `json:"addedKeys"`
			RemovedKeys []string `json:"removedKeys"`
			ChangedKeys []string `json:"changedKeys"`
		} `json:"changeSummary"`
	} `json:"plan"`
	Raw json.RawMessage `json:"-"`
}

// Operation is one durable step of an activation on the tenant.
type Operation struct {
	ID                            string          `json:"id"`
	Kind                          string          `json:"kind"`
	State                         string          `json:"state"`
	Phase                         string          `json:"phase"`
	Revision                      json.Number     `json:"revision"`
	PackageHash                   string          `json:"packageHash"`
	ExpectedActiveConfigurationID *string         `json:"expectedActiveConfigurationId"`
	CompletedSteps                int             `json:"completedSteps"`
	TotalSteps                    int             `json:"totalSteps"`
	ErrorCode                     string          `json:"errorCode"`
	Result                        json.RawMessage `json:"result"`
}

// Proof binds an operation to exactly what was reviewed.
type Proof struct {
	Revision       json.Number
	PackageHash    string
	ExpectedActive *string
	// Restoration publishes a version that was active before from its kept preparation.
	Restoration bool
}

func (o Operation) proves(p Proof) bool {
	return o.Revision.String() == p.Revision.String() && o.PackageHash == p.PackageHash &&
		value(o.ExpectedActiveConfigurationID) == value(p.ExpectedActive)
}

func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Activator reviews stored versions and runs the durable operations that activate them;
// HTTP implements it.
type Activator interface {
	Client
	Review(configurationID string) (Review, error)
	Snapshot(configurationID string) (Entry, error)
	Operations(configurationID string) ([]Operation, error)
	Operation(configurationID, operationID string) (Operation, error)
	// StartOperation is idempotent by requestID: the tenant replays a known request.
	StartOperation(configurationID, requestID, kind string, proof Proof) (Operation, error)
	// Seed creates the organization a version seeds where the tenant lacks it; dryRun only
	// reports. It never changes or removes what the tenant has.
	Seed(configurationID string, dryRun bool) (SeedResult, error)
}

// SeedEntry names one unit, person or relation.
type SeedEntry struct {
	Kind string `json:"kind"`
	Key  string `json:"key"`
}

// SeedProblem is a seed the tenant did not apply, and why.
type SeedProblem struct {
	Kind    string `json:"kind"`
	Key     string `json:"key"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SeedResult is what applying a version's organization seeds created and kept.
type SeedResult struct {
	DryRun   bool          `json:"dryRun"`
	Created  []SeedEntry   `json:"created"`
	Kept     []SeedEntry   `json:"kept"`
	Problems []SeedProblem `json:"problems"`
	Raw      []byte        `json:"-"`
}

func (t HTTP) Review(id string) (Review, error) {
	r, err := t.call("POST", "/admin/configurations/"+url.PathEscape(id)+"/activation-review", nil, "", nil)
	if err != nil {
		return Review{}, err
	}
	var review Review
	if err := decoded(r, "Reviewing the activation", &review); err != nil {
		return Review{}, err
	}
	review.Raw = r.body
	return review, nil
}

func (t HTTP) Operations(id string) ([]Operation, error) {
	r, err := t.call("GET", "/admin/configurations/"+url.PathEscape(id)+"/operations", nil, "", nil)
	if err != nil {
		return nil, err
	}
	var list []Operation
	return list, decoded(r, "Listing operations", &list)
}

func (t HTTP) Operation(id, operation string) (Operation, error) {
	r, err := t.call("GET", "/admin/configurations/"+url.PathEscape(id)+"/operations/"+url.PathEscape(operation), nil, "", nil)
	if err != nil {
		return Operation{}, err
	}
	var o Operation
	return o, retryable(r, decoded(r, "Reading the operation", &o))
}

func (t HTTP) StartOperation(id, requestID, kind string, proof Proof) (Operation, error) {
	revision, err := proof.Revision.Int64()
	if err != nil {
		return Operation{}, fail("The reviewed revision is not a number")
	}
	body, _ := json.Marshal(map[string]any{"requestId": requestID, "kind": kind, "revision": revision,
		"packageHash": proof.PackageHash, "expectedActiveConfigurationId": proof.ExpectedActive,
		"restoration": proof.Restoration})
	r, err := t.call("POST", "/admin/configurations/"+url.PathEscape(id)+"/operations", body, "application/json", nil)
	if err != nil {
		return Operation{}, err
	}
	if r.status == 409 {
		return Operation{}, fail("%v; run `mozaik review` again", decoded(r, kind, nil))
	}
	var o Operation
	return o, retryable(r, decoded(r, kind, &o))
}

func (t HTTP) Seed(id string, dryRun bool) (SeedResult, error) {
	path := "/admin/configurations/" + url.PathEscape(id) + "/organization-seeds"
	if dryRun {
		path += "?dryRun=true"
	}
	r, err := t.call("POST", path, nil, "", nil)
	if err != nil {
		return SeedResult{}, err
	}
	var result SeedResult
	if err := decoded(r, "Applying the organization seeds", &result); err != nil {
		return SeedResult{}, err
	}
	result.Raw = r.body
	return result, nil
}

func (t HTTP) Snapshot(id string) (Entry, error) {
	r, err := t.call("GET", "/admin/configurations/"+url.PathEscape(id)+"/snapshot", nil, "", nil)
	if err != nil {
		return Entry{}, err
	}
	var e Entry
	return e, decoded(r, "Reading the version", &e)
}

// Resolve names the stored version to review or activate: the given id, else the one
// holding this checkout's package (as `push` stored it).
func Resolve(c Client, source []byte, id string) (string, error) {
	if id != "" {
		return id, nil
	}
	_, hash, invalid, err := c.Export(source)
	if err != nil {
		return "", err
	}
	if invalid != nil {
		return "", fail("The package is not valid; run `mozaik validate`")
	}
	list, err := c.Configurations()
	if err != nil {
		return "", err
	}
	for _, e := range list {
		if e.Configuration.PackageContentHash == hash && e.Configuration.Status != "ARCHIVED" {
			return e.Configuration.ID, nil
		}
	}
	return "", fail("This checkout is not stored on the tenant; run `mozaik push` first, or name a version id")
}

// Blocked lists why a reviewed version cannot be activated, or nothing.
func Blocked(r Review) []string {
	var reasons []string
	for _, i := range r.Validation.Issues {
		if i.Severity == "error" {
			reasons = append(reasons, i.Code+" "+i.Path+" "+i.Message)
		}
	}
	for _, i := range r.Plan.BlockingIssues {
		reasons = append(reasons, i.Code+" "+i.Path+" "+i.Message)
	}
	if len(reasons) == 0 && (!r.Validation.Valid || !r.Plan.ActivationAllowed) {
		reasons = append(reasons, "the tenant does not allow this activation")
	}
	return reasons
}

// Steps are the durable operations that activate a version, in order.
var Steps = []string{"PREPARE_RELEASE", "PREPARE_RUNTIME", "PUBLISH"}

// How often an operation is read, and how long the CLI waits for one; tests shorten them.
var (
	PollEvery  = time.Second
	WaitAtMost = 15 * time.Minute
)

// Activate activates exactly the reviewed version. It reviews it, asks confirm, and runs the
// tenant's durable steps (Steps), each bound to the reviewed revision, package hash and
// active configuration, so that any change since the review is refused. Running it again
// resumes: finished steps are skipped and a running one is awaited. progress gets each
// change of a step's state.
func Activate(c Activator, id string, confirm func(Review) error, progress func(string)) (*ojson.Object, error) {
	review, err := c.Review(id)
	if InMaintenance(err) {
		// The tenant reviews nothing while in maintenance, but its operations stay reachable:
		// resume the stopped activation with the proof it was started with.
		return resume(c, id, progress, err)
	}
	if err != nil {
		return nil, err
	}
	s := review.Snapshot
	id = s.Configuration.ID
	result := ojson.O("configurationId", id, "versionLabel", s.Configuration.VersionLabel)
	if s.ActiveConfigurationID == id {
		// Active already; finish a publication whose follow-up failed, if any.
		history, err := c.Operations(id)
		if err != nil {
			return nil, err
		}
		last := latest(history, "PUBLISH", nil)
		if last == nil || followUp(*last) != "FAILED" {
			return result.Set("state", "ALREADY_ACTIVE"), nil
		}
		proof := Proof{Revision: s.Revision, PackageHash: s.Configuration.PackageContentHash, ExpectedActive: &id}
		if _, err := step(c, id, "PUBLISH", proof, nil, progress); err != nil {
			return nil, err
		}
		return result.Set("state", "FOLLOW_UP_COMPLETED"), nil
	}
	if reasons := Blocked(review); len(reasons) > 0 {
		return nil, fail("Activation is blocked:\n  %s", strings.Join(reasons, "\n  "))
	}
	if err := confirm(review); err != nil {
		return nil, err
	}
	proof := Proof{Revision: s.Revision, PackageHash: s.Configuration.PackageContentHash}
	if s.ActiveConfigurationID != "" {
		previous := s.ActiveConfigurationID
		proof.ExpectedActive = &previous
	}
	steps := Steps
	if s.Configuration.ActivatedAt != "" {
		// A version that was active before is published again from the preparation the
		// tenant kept: a published release is immutable, so it is never prepared twice.
		if !review.PreparedPublication {
			return nil, fail("Version %s was active before and the tenant kept no prepared release of it; push it again as a new version",
				firstOf(fmt.Sprint(s.Configuration.VersionLabel), id))
		}
		proof.Restoration, steps = true, []string{"PUBLISH"}
	}
	history, err := c.Operations(id)
	if err != nil {
		return nil, err
	}
	if proof.Restoration {
		history = restorationsUnderway(history)
	} else {
		history = withoutStalePreparations(history)
	}
	for _, kind := range steps {
		if _, err := step(c, id, kind, proof, history, progress); err != nil {
			return nil, err
		}
	}
	after, err := c.Snapshot(id)
	if err != nil {
		return nil, err
	}
	if after.ActiveConfigurationID != id || after.Configuration.PackageContentHash != proof.PackageHash {
		return nil, fail("The tenant finished publishing but reports %s as active; check `mozaik status`", after.ActiveConfigurationID)
	}
	if proof.Restoration {
		result.Set("restored", true)
	}
	return result.Set("state", "ACTIVATED").Set("previousActiveConfigurationId", nilIfEmpty(value(proof.ExpectedActive))), nil
}

// resume restarts the runtime preparation and publication of a version whose activation
// stopped while the tenant was in maintenance, bound to the revision, package hash and active
// configuration the stopped operation was started with.
func resume(c Activator, id string, progress func(string), refused error) (*ojson.Object, error) {
	history, err := c.Operations(id)
	if err != nil {
		return nil, err
	}
	stopped := latest(history, "PREPARE_RUNTIME", nil)
	if stopped == nil || stopped.State == "SUCCEEDED" && latest(history, "PUBLISH", nil) != nil {
		return nil, fail("%v; version %s has no stopped activation to resume, so another version holds the maintenance", refused, id)
	}
	s, err := c.Snapshot(id)
	if err != nil {
		return nil, err
	}
	proof := Proof{Revision: stopped.Revision, PackageHash: stopped.PackageHash, ExpectedActive: stopped.ExpectedActiveConfigurationID}
	if progress != nil {
		progress(fmt.Sprintf("The tenant is in maintenance: resuming the stopped activation of %s (%s)",
			firstOf(fmt.Sprint(s.Configuration.VersionLabel), id), firstOf(stopped.ErrorCode, stopped.State)))
	}
	for _, kind := range Steps[1:] {
		if _, err := step(c, id, kind, proof, history, progress); err != nil {
			return nil, fail("%v\nThe tenant stays in maintenance. If it stops the same way again, only a platform "+
				"administrator can release it: report the failure code and stop changing the configuration", err)
		}
	}
	after, err := c.Snapshot(id)
	if err != nil {
		return nil, err
	}
	if after.ActiveConfigurationID != id {
		return nil, fail("The tenant finished publishing but reports %s as active; check `mozaik status`", after.ActiveConfigurationID)
	}
	return ojson.O("configurationId", id, "versionLabel", s.Configuration.VersionLabel).Set("state", "ACTIVATED").
		Set("previousActiveConfigurationId", nilIfEmpty(value(proof.ExpectedActive))), nil
}

// Stopped names the version whose activation holds the tenant in maintenance: the newest
// version, not active, whose runtime preparation did not succeed. It reads only what the
// tenant serves during maintenance.
func Stopped(c Activator) (string, error) {
	list, err := c.Configurations()
	if err != nil {
		return "", err
	}
	for i := len(list) - 1; i >= 0; i-- {
		e := list[i]
		if e.Configuration.ID == "" || e.Configuration.ID == e.ActiveConfigurationID || e.Configuration.Status == "ARCHIVED" {
			continue
		}
		history, err := c.Operations(e.Configuration.ID)
		if err != nil {
			continue
		}
		if op := latest(history, "PREPARE_RUNTIME", nil); op != nil && op.State != "SUCCEEDED" {
			return e.Configuration.ID, nil
		}
	}
	return "", fail("The tenant is in configuration maintenance, but no stored version has a stopped activation; ask a platform administrator")
}

// latest is the newest operation of a kind (for a proof, unless nil) that is not stale.
func latest(history []Operation, kind string, proof *Proof) *Operation {
	var found *Operation
	for i := range history {
		o := &history[i]
		if o.Kind == kind && o.State != "STALE" && (proof == nil || o.proves(*proof)) {
			found = o // the tenant lists them oldest first
		}
	}
	return found
}

// withoutStalePreparations drops the runtime preparations a later publication refused because
// shared state changed after them: the tenant renews the basis of the same version when it is
// prepared again, so the next run prepares it again instead of retrying that publication.
func withoutStalePreparations(history []Operation) []Operation {
	stale := -1
	for i, o := range history {
		if o.Kind == "PUBLISH" && o.State != "SUCCEEDED" &&
			(o.ErrorCode == "PUBLICATION_BASELINE_CHANGED" || o.ErrorCode == "SHARED_STATE_CHANGED") {
			stale = i // the tenant lists them oldest first
		}
	}
	if stale < 0 {
		return history
	}
	var kept []Operation
	for i, o := range history {
		if i > stale || o.Kind != "PREPARE_RUNTIME" && o.Kind != "PUBLISH" {
			kept = append(kept, o)
		}
	}
	return kept
}

// restorationsUnderway keeps the restorations still running. A finished operation of a
// version that is not active belongs to an earlier activation, which a restoration with the
// same proof (the same version replacing the same one again) must not count as done.
func restorationsUnderway(history []Operation) []Operation {
	var kept []Operation
	for _, o := range history {
		var r struct {
			Restoration bool `json:"restoration"`
		}
		json.Unmarshal(o.Result, &r)
		if r.Restoration && (o.State == "QUEUED" || o.State == "RUNNING") {
			kept = append(kept, o)
		}
	}
	return kept
}

func followUp(o Operation) string {
	var r struct {
		FollowUpState string `json:"followUpState"`
	}
	json.Unmarshal(o.Result, &r)
	return r.FollowUpState
}

// step runs one durable operation to its end: it reuses a finished or running one for the
// same proof, or starts it. A lost answer to the start is retried with the same request id,
// which the tenant replays instead of starting a second operation.
func step(c Activator, id, kind string, proof Proof, history []Operation, progress func(string)) (Operation, error) {
	op := latest(history, kind, &proof)
	if op != nil && op.State == "SUCCEEDED" && (kind != "PUBLISH" || followUp(*op) == "SUCCEEDED") {
		return *op, nil
	}
	var current Operation
	if op != nil && (op.State == "QUEUED" || op.State == "RUNNING" || (op.State == "SUCCEEDED" && followUp(*op) != "FAILED")) {
		current = *op
	} else {
		request := uuid()
		var err error
		for attempt := 1; ; attempt++ {
			if current, err = c.StartOperation(id, request, kind, proof); err == nil {
				break
			}
			var refused *Error
			if errors.As(err, &refused) || attempt == 3 {
				return Operation{}, err
			}
			time.Sleep(PollEvery)
		}
	}
	deadline := time.Now().Add(WaitAtMost)
	last := ""
	for {
		state := fmt.Sprintf("%s: %s", kind, current.State)
		if current.Phase != "" && current.Phase != current.State {
			state += " / " + current.Phase
		}
		if current.TotalSteps > 0 {
			state += fmt.Sprintf(" (%d/%d)", current.CompletedSteps, current.TotalSteps)
		}
		if state != last && progress != nil {
			progress(state)
			last = state
		}
		switch current.State {
		case "SUCCEEDED":
			var r struct {
				PublicationReady *bool `json:"publicationReady"`
			}
			json.Unmarshal(current.Result, &r)
			if kind == "PREPARE_RUNTIME" && (r.PublicationReady == nil || !*r.PublicationReady) {
				return current, fail("Runtime preparation finished without publication readiness")
			}
			if kind != "PUBLISH" || followUp(current) == "SUCCEEDED" {
				return current, nil
			}
			if followUp(current) == "FAILED" {
				return current, fail("The version is active, but synchronization after publication failed; " +
					"run `mozaik activate` again to retry it")
			}
		case "QUEUED", "RUNNING":
		default:
			return current, fail("%s stopped: %s%s", kind, firstOf(current.ErrorCode, current.State), blockers(current))
		}
		if time.Now().After(deadline) {
			return current, fail("%s is still running; run `mozaik activate` again to keep waiting", kind)
		}
		time.Sleep(PollEvery)
		next, err := c.Operation(id, current.ID)
		if err != nil {
			var refused *Error
			if errors.As(err, &refused) {
				return current, err
			}
			continue // a lost read is read again
		}
		current = next
	}
}

// retryable turns a server failure (5xx) into an error the activation may retry: its
// requests are idempotent, and the server may have acted on it.
func retryable(r response, err error) error {
	if err != nil && r.status >= 500 {
		return errors.New(err.Error())
	}
	return err
}

func firstOf(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func blockers(o Operation) string {
	var r struct {
		RuntimeBlockers []struct {
			Code    string `json:"code"`
			Path    string `json:"path"`
			Message string `json:"message"`
		} `json:"runtimeBlockers"`
	}
	json.Unmarshal(o.Result, &r)
	text := ""
	for i, b := range r.RuntimeBlockers {
		if i == 8 {
			text += fmt.Sprintf("\n  %d more", len(r.RuntimeBlockers)-8)
			break
		}
		text += "\n  " + strings.TrimSpace(b.Code+" "+b.Path+" "+b.Message)
	}
	return text
}

func uuid() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
