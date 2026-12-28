package web

import (
	"database/sql"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"finly/backend/storage"
	kit "github.com/comhendrik/appkit/auth"
	"github.com/comhendrik/appkit/authtest"
	"github.com/gin-gonic/gin"
)

// testApp gives tests direct access to the database behind a server.
type testApp struct {
	*storage.DB
	path string
	raw  *sql.DB
}

func setupLoginTest(t *testing.T) (*testApp, *authtest.Provider, string) {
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

	fake := authtest.New(authtest.User{})
	t.Cleanup(fake.Close)
	server := httptest.NewUnstartedServer(nil)
	client, err := kit.NewClient(fake.Config("http://" + server.Listener.Addr().String()))
	if err != nil {
		t.Fatal(err)
	}
	app, err := NewServer(db, client)
	if err != nil {
		t.Fatal(err)
	}
	router, err := app.Router()
	if err != nil {
		t.Fatal(err)
	}
	server.Config.Handler = router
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
	fake.SetUser(authtest.User{Subject: "sub-1", Username: "Hendrik"})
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
	fake.SetUser(authtest.User{Subject: "sub-1", Username: "renamed"})
	if _, _, body := request(t, browser(), "GET", base+"/auth/login", nil); !strings.Contains(body, "Miete-Test") || !strings.Contains(body, "Edeka") {
		t.Fatal("renamed user lost the account")
	}
	// Another identity with the same name gets its own account.
	fake.SetUser(authtest.User{Subject: "sub-2", Username: "hendrik"})
	if status, _, body := request(t, browser(), "GET", base+"/auth/login", nil); status != 200 || strings.Contains(body, "Miete-Test") {
		t.Fatal("account exposed to another identity")
	}
	if n := count(t, app, `SELECT count(*) FROM finly_users WHERE username_key IN ('hendrik', 'hendrik-2')`); n != 2 {
		t.Fatalf("got %d accounts, want 2", n)
	}
}

func TestSessionLifecycle(t *testing.T) {
	app, fake, base := setupLoginTest(t)
	fake.SetUser(authtest.User{Subject: "sub-1", Username: "neu"})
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
	fake.SetUser(authtest.User{Subject: "sub-1", Username: "neu"})
	check := func(name, target string, want int) {
		t.Helper()
		if status, _, _ := request(t, browser(), "GET", target, nil); status != want {
			t.Errorf("%s: got %d, want %d", name, status, want)
		}
	}
	check("callback without transaction", base+"/auth/callback?code=code&state=x", 400)
	fake.Corrupt(true, false)
	check("wrong nonce", base+"/auth/login", 401)
	fake.Corrupt(false, true)
	check("wrong audience", base+"/auth/login", 401)
	if count(t, app, `SELECT (SELECT count(*) FROM finly_users) + (SELECT count(*) FROM finly_sessions)`) != 0 {
		t.Fatal("rejected login left data behind")
	}
}
