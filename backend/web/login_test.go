package web

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"finly/backend/auth"
	"finly/backend/storage"
	"github.com/gin-gonic/gin"
)

// fakePocketID approves every authorization request for the current user.
type fakePocketID struct {
	*httptest.Server
	key                         *rsa.PrivateKey
	subject, username, audience string
	badNonce                    bool
	nonce, challenge            string
}

func newFakePocketID(t *testing.T) *fakePocketID {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	fake := &fakePocketID{key: key, audience: "finly"}
	mux := http.NewServeMux()
	encode := base64.RawURLEncoding.EncodeToString
	reply := func(w http.ResponseWriter, value any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(value)
	}
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		reply(w, map[string]any{
			"issuer": fake.URL, "authorization_endpoint": fake.URL + "/authorize", "token_endpoint": fake.URL + "/token", "jwks_uri": fake.URL + "/jwks",
			"id_token_signing_alg_values_supported": []string{"RS256"}, "code_challenge_methods_supported": []string{"S256"},
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		reply(w, map[string]any{"keys": []any{map[string]string{"kty": "RSA", "alg": "RS256", "use": "sig", "kid": "1", "n": encode(key.N.Bytes()), "e": encode(big.NewInt(int64(key.E)).Bytes())}}})
	})
	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		fake.nonce, fake.challenge = query.Get("nonce"), query.Get("code_challenge")
		http.Redirect(w, r, query.Get("redirect_uri")+"?"+url.Values{"code": {"code"}, "state": {query.Get("state")}, "iss": {fake.URL}}.Encode(), http.StatusFound)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		digest := sha256.Sum256([]byte(r.FormValue("code_verifier")))
		if encode(digest[:]) != fake.challenge || r.FormValue("client_secret") != "secret" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		nonce := fake.nonce
		if fake.badNonce {
			nonce = "other"
		}
		claims, _ := json.Marshal(map[string]any{"iss": fake.URL, "aud": fake.audience, "sub": fake.subject, "preferred_username": fake.username, "nonce": nonce, "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix()})
		payload := encode([]byte(`{"alg":"RS256","kid":"1"}`)) + "." + encode(claims)
		hash := sha256.Sum256([]byte(payload))
		signature, _ := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hash[:])
		reply(w, map[string]any{"access_token": "x", "token_type": "Bearer", "id_token": payload + "." + encode(signature)})
	})
	fake.Server = httptest.NewServer(mux)
	t.Cleanup(fake.Close)
	return fake
}

// testApp gives tests direct access to the database behind a server.
type testApp struct {
	*storage.DB
	path string
	raw  *sql.DB
}

func setupLoginTest(t *testing.T) (*testApp, *fakePocketID, string) {
	path := filepath.Join(t.TempDir(), "data", "finly.db")
	db, err := storage.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { raw.Close() })
	t.Chdir(filepath.Join("..", "..")) // templates are loaded from the project directory
	gin.SetMode(gin.TestMode)

	fake := newFakePocketID(t)
	server := httptest.NewUnstartedServer(nil)
	client, err := auth.NewClient(auth.Config{
		Issuer: fake.URL, ClientID: "finly", ClientSecret: "secret",
		RedirectURI: "http://" + server.Listener.Addr().String() + "/auth/callback", HTTPClient: fake.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	server.Config.Handler = NewServer(db, client, false).Router()
	server.Start()
	t.Cleanup(server.Close)
	return &testApp{DB: db, path: path, raw: raw}, fake, server.URL
}

func mustExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func browser() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar}
}

func request(t *testing.T, client *http.Client, method, target string, form url.Values) (int, string, string) {
	t.Helper()
	req, _ := http.NewRequest(method, target, strings.NewReader(form.Encode()))
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", target)
	}
	response, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	return response.StatusCode, response.Request.URL.Path, string(body)
}

func count(t *testing.T, app *testApp, query string) int {
	t.Helper()
	var result int
	if err := app.raw.QueryRow(query).Scan(&result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestAccountsBelongToIdentity(t *testing.T) {
	app, fake, base := setupLoginTest(t)
	fake.subject, fake.username = "sub-1", "Hendrik"
	client := browser()
	request(t, client, "GET", base+"/auth/login", nil)
	request(t, client, "POST", base+"/standard-expenses", url.Values{"name": {"Miete-Test"}, "amount": {"5"}})
	_, _, page := request(t, client, "POST", base+"/settings/api-key", nil)
	_, page, _ = strings.Cut(page, `rows="6">`)
	apiKey, _, _ := strings.Cut(page, "<")

	for _, test := range []struct {
		token string
		want  int
	}{{apiKey, 201}, {"", 401}} {
		req, _ := http.NewRequest("POST", base+"/api/v1/expenses", strings.NewReader(`{"name":"Edeka","amount":"12,50"}`))
		if test.token != "" {
			req.Header.Set("Authorization", "Bearer "+test.token)
		}
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != test.want {
			t.Fatalf("API returned %d, want %d", response.StatusCode, test.want)
		}
	}

	// A restart and a rename in Pocket ID keep the account.
	restarted, err := storage.Open(app.path)
	if err != nil {
		t.Fatal(err)
	}
	restarted.Close()
	fake.username = "renamed"
	if _, _, body := request(t, browser(), "GET", base+"/auth/login", nil); !strings.Contains(body, "Miete-Test") || !strings.Contains(body, "Edeka") {
		t.Fatal("renamed user lost the account")
	}
	// Another identity with the same name gets its own account.
	fake.subject, fake.username = "sub-2", "hendrik"
	if status, _, body := request(t, browser(), "GET", base+"/auth/login", nil); status != 200 || strings.Contains(body, "Miete-Test") {
		t.Fatal("account exposed to another identity")
	}
	if n := count(t, app, `SELECT count(*) FROM finly_users WHERE username_key IN ('hendrik', 'hendrik-2')`); n != 2 {
		t.Fatalf("got %d accounts, want 2", n)
	}
}

func TestSessionLifecycle(t *testing.T) {
	app, fake, base := setupLoginTest(t)
	fake.subject, fake.username = "sub-1", "neu"
	client := browser()
	if _, path, _ := request(t, client, "GET", base+"/", nil); path != "/login" {
		t.Fatalf("anonymous request ended at %s", path)
	}
	request(t, client, "GET", base+"/auth/login", nil)
	if count(t, app, `SELECT count(*) FROM finly_oidc_transactions`) != 0 {
		t.Fatal("login transaction can be used again")
	}
	if status, _, body := request(t, client, "GET", base+"/?tab=account", nil); status != 200 || !strings.Contains(body, ">neu<") || strings.Contains(body, `type="password"`) {
		t.Fatal("account page is wrong")
	}
	if status, _, body := request(t, client, "POST", base+"/settings/api-key", nil); status != 200 || !strings.Contains(body, "eyJ") {
		t.Fatalf("API key not created: %d", status)
	}

	baseURL, _ := url.Parse(base)
	oldCookies := client.Jar.Cookies(baseURL)
	request(t, client, "POST", base+"/logout", nil)
	client.Jar.SetCookies(baseURL, oldCookies)
	if _, path, _ := request(t, client, "GET", base+"/", nil); path != "/login" {
		t.Fatal("session survived logout")
	}

	request(t, client, "GET", base+"/auth/login", nil)
	mustExec(t, app.raw, `UPDATE finly_sessions SET expires_at = unixepoch()`)
	if _, path, _ := request(t, client, "GET", base+"/", nil); path != "/login" {
		t.Fatal("expired session accepted")
	}

	request(t, client, "GET", base+"/auth/login", nil)
	request(t, client, "POST", base+"/account/delete", url.Values{"confirm_username": {"falsch"}})
	if count(t, app, `SELECT count(*) FROM finly_users`) != 1 {
		t.Fatal("deleted without confirmation")
	}
	if _, path, _ := request(t, client, "POST", base+"/account/delete", url.Values{"confirm_username": {"neu"}}); path != "/login" {
		t.Fatalf("deletion ended at %s", path)
	}
	if count(t, app, `SELECT (SELECT count(*) FROM finly_users) + (SELECT count(*) FROM finly_tenant_state) + (SELECT count(*) FROM finly_sessions)`) != 0 {
		t.Fatal("account data left behind")
	}
}

func TestInvalidLoginsAreRejected(t *testing.T) {
	app, fake, base := setupLoginTest(t)
	fake.subject, fake.username = "sub-1", "neu"
	check := func(name, target string, want int) {
		t.Helper()
		if status, _, _ := request(t, browser(), "GET", target, nil); status != want {
			t.Errorf("%s: got %d, want %d", name, status, want)
		}
	}
	check("callback without transaction", base+"/auth/callback?code=code&state=x", 400)
	fake.badNonce = true
	check("wrong nonce", base+"/auth/login", 401)
	fake.badNonce, fake.audience = false, "other-client"
	check("wrong audience", base+"/auth/login", 401)
	if count(t, app, `SELECT (SELECT count(*) FROM finly_users) + (SELECT count(*) FROM finly_sessions)`) != 0 {
		t.Fatal("rejected login left data behind")
	}
}
