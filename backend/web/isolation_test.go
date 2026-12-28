package web

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/comhendrik/appkit/authtest"
)

// Several requests of two accounts at once must neither mix the accounts nor
// lose a change.
func TestParallelRequestsKeepAccountsApart(t *testing.T) {
	app, fake, base := setupLoginTest(t)
	const parallel = 20
	names := []string{"anna", "ben"}
	clients := make(map[string]*http.Client)
	tokens := make(map[string]string)
	for _, name := range names {
		fake.SetUser(authtest.User{Subject: "sub-" + name, Username: name})
		clients[name] = browser()
		request(t, clients[name], "GET", base+"/auth/login", nil)
		_, _, page := request(t, clients[name], "POST", base+"/settings/api-key", nil)
		_, page, _ = strings.Cut(page, `rows="6">`)
		tokens[name], _, _ = strings.Cut(page, "<")
	}

	send := func(name, method, target, contentType, body string) (int, string) {
		req, _ := http.NewRequest(method, base+target, strings.NewReader(body))
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Origin", base)
		client := clients[name]
		if strings.HasPrefix(target, "/api/") {
			client = http.DefaultClient
			req.Header.Set("Authorization", "Bearer "+tokens[name])
		}
		response, err := client.Do(req)
		if err != nil {
			t.Error(err)
			return 0, ""
		}
		defer response.Body.Close()
		page, err := io.ReadAll(response.Body)
		if err != nil {
			t.Error(err)
		}
		return response.StatusCode, string(page)
	}

	var group sync.WaitGroup
	for i, name := range names {
		other := names[1-i]
		for n := range parallel {
			group.Go(func() {
				form := url.Values{"name": {fmt.Sprintf("web-%s-%d", name, n)}, "amount": {"1"}}
				if status, _ := send(name, "POST", "/standard-expenses", "application/x-www-form-urlencoded", form.Encode()); status != 200 {
					t.Errorf("form of %s returned %d", name, status)
				}
			})
			group.Go(func() {
				body := fmt.Sprintf(`{"name":"api-%s-%d","amount":"1"}`, name, n)
				if status, _ := send(name, "POST", "/api/v1/expenses", "application/json", body); status != 201 {
					t.Errorf("API of %s returned %d", name, status)
				}
			})
			group.Go(func() {
				if status, page := send(name, "GET", "/", "", ""); status != 200 || strings.Contains(page, "-"+other+"-") {
					t.Errorf("page of %s returned %d or shows data of %s", name, status, other)
				}
			})
		}
	}
	group.Wait()

	for _, name := range names {
		loaded, err := app.LoadAccount(name)
		if err != nil {
			t.Fatal(err)
		}
		expenses := loaded.State.Months[loaded.State.ActiveMonth].StandardExpenses
		if len(expenses) != 2*parallel {
			t.Errorf("%s has %d expenses, want %d", name, len(expenses), 2*parallel)
		}
		for _, expense := range expenses {
			if !strings.Contains(expense.Name, "-"+name+"-") {
				t.Errorf("%s has the expense %q", name, expense.Name)
			}
		}
	}
}
