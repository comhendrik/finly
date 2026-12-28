package web

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/comhendrik/appkit/authtest"
)

func TestExportImportAndDeletion(t *testing.T) {
	app, fake, base := setupLoginTest(t)
	login := func(subject, username string) *http.Client {
		t.Helper()
		fake.SetUser(authtest.User{Subject: subject, Username: username})
		client := browser()
		request(t, client, "GET", base+"/auth/login", nil)
		request(t, client, "POST", base+"/settings/active-month", url.Values{"active_month": {"2026-01"}, "skip_closing": {"yes"}})
		return client
	}
	overview := func(client *http.Client) string {
		t.Helper()
		_, _, body := request(t, client, "GET", base+"/", nil)
		return body
	}
	upload := func(client *http.Client, contents, confirm string) string {
		t.Helper()
		var form bytes.Buffer
		writer := multipart.NewWriter(&form)
		writer.WriteField("replace_months", confirm)
		file, _ := writer.CreateFormFile("file", "export.json")
		io.WriteString(file, contents)
		writer.Close()
		req, _ := http.NewRequest("POST", base+"/account/import", &form)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("Origin", base)
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		query := response.Request.URL.Query()
		return query.Get("account_error") + query.Get("account_notice")
	}

	first, second := login("sub-1", "eins"), login("sub-2", "zwei")
	request(t, first, "POST", base+"/standard-expenses", url.Values{"name": {"Nur-Eins"}, "amount": {"5"}, "date": {"2026-01-03"}})
	if strings.Contains(overview(second), "Nur-Eins") {
		t.Fatal("expense visible in another account")
	}

	_, _, export := request(t, first, "GET", base+"/account/export?from_month=2026-01&to_month=2026-02", nil)
	if !strings.Contains(export, "Nur-Eins") || !strings.Contains(export, `"2026-02"`) {
		t.Fatalf("export is incomplete: %s", export)
	}
	for _, secret := range []string{"jwt_secret", "api_key_hash", "eins"} {
		if strings.Contains(export, secret) {
			t.Fatalf("export contains %q", secret)
		}
	}
	if _, path, body := request(t, first, "GET", base+"/account/export?from_month=2026-02&to_month=2026-01", nil); path != "/" || strings.Contains(body, `"format"`) {
		t.Fatal("reversed range was exported")
	}

	for _, test := range []struct{ contents, confirm, want string }{
		{export, "", "confirm-import"},
		{"{}", "yes", "invalid-import-file"},
		{export + "{}", "yes", "invalid-import-file"},
	} {
		if got := upload(second, test.contents, test.confirm); got != test.want {
			t.Fatalf("import returned %q, want %q", got, test.want)
		}
	}
	if strings.Contains(overview(second), "Nur-Eins") {
		t.Fatal("rejected import changed the account")
	}
	if got := upload(second, export, "yes"); got != "imported" || !strings.Contains(overview(second), "Nur-Eins") {
		t.Fatalf("import returned %q or lacks the data", got)
	}

	// Deleting needs the account name and leaves other accounts alone.
	request(t, first, "POST", base+"/account/delete", url.Values{"confirm_username": {"zwei"}})
	if n := count(t, app, `SELECT count(*) FROM finly_users`); n != 2 {
		t.Fatalf("got %d accounts after a wrong confirmation, want 2", n)
	}
	if _, path, _ := request(t, first, "POST", base+"/account/delete", url.Values{"confirm_username": {"EINS"}}); path != "/login" {
		t.Fatalf("deletion led to %s", path)
	}
	if n := count(t, app, `SELECT (SELECT count(*) FROM finly_users) + (SELECT count(*) FROM finly_tenant_state) + (SELECT count(*) FROM finly_sessions)`); n != 3 {
		t.Fatalf("got %d remaining rows, want 3", n)
	}
	if _, path, _ := request(t, first, "GET", base+"/", nil); path != "/login" {
		t.Fatal("deleted account is still signed in")
	}
	if !strings.Contains(overview(second), "Nur-Eins") {
		t.Fatal("other account lost its data")
	}
}
