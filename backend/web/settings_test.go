package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"finly/backend/domain"

	"github.com/comhendrik/appkit/authtest"
)

func TestSettingsAndAPIMappings(t *testing.T) {
	app, fake, base := setupLoginTest(t)
	fake.SetUser(authtest.User{Subject: "sub-1", Username: "neu"})
	client := browser()
	request(t, client, "GET", base+"/auth/login", nil)
	post := func(want int, path string, form url.Values) string {
		t.Helper()
		status, _, body := request(t, client, "POST", base+path, form)
		if status != want {
			t.Fatalf("%s returned %d, want %d: %s", path, status, want, body)
		}
		return body
	}
	state := func() domain.Store {
		t.Helper()
		loaded, err := app.LoadAccount("neu")
		if err != nil {
			t.Fatal(err)
		}
		return loaded.State
	}

	post(200, "/settings/active-month", url.Values{"active_month": {"2026-01"}})
	post(200, "/settings", url.Values{
		"income":         {"2000,50"},
		"new_fixed_name": {"Miete", "Strom", ""}, "new_fixed_amount": {"800", "60", "5"},
		"new_budget_name": {"Essen", "Freizeit"}, "new_budget_amount": {"300", "100"},
		"new_mapping_category": {"Essen", "Essen", "Fehlt"}, "new_mapping_pattern": {"^edeka", "rewe|aldi", "tankstelle"},
	})
	before := state()
	month := before.Months["2026-01"]
	if month.Income != 2000.5 || len(month.FixedCosts) != 2 || len(month.Budgets) != 2 {
		t.Fatalf("settings not saved: %+v", month)
	}
	if len(before.APIMappings) != 2 || !reflect.DeepEqual(before.APIMappings[0].Names, []string{"^edeka", "rewe|aldi"}) {
		t.Fatalf("mappings of one category not merged: %+v", before.APIMappings)
	}

	// An invalid pattern saves nothing.
	post(400, "/settings", url.Values{"income": {"1"}, "new_mapping_category": {"Essen"}, "new_mapping_pattern": {"("}})
	if got := state(); !reflect.DeepEqual(got, before) {
		t.Fatalf("invalid settings changed the data: %+v", got)
	}

	// The API uses only the mapping and ignores a submitted category.
	_, token, _ := strings.Cut(post(200, "/settings/api-key", nil), `rows="6">`)
	token, _, _ = strings.Cut(token, "<")
	send := func(body string) (int, string, string) {
		t.Helper()
		req, _ := http.NewRequest("POST", base+"/api/v1/expenses", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		var reply struct {
			Month   string         `json:"month"`
			Expense domain.Expense `json:"expense"`
		}
		json.NewDecoder(response.Body).Decode(&reply)
		return response.StatusCode, reply.Month, reply.Expense.Category
	}
	for name, want := range map[string]string{"EDEKA Markt": "Essen", "Zum Aldi": "Essen", "Tankstelle": "", "Kino": ""} {
		status, monthKey, category := send(`{"name":"` + name + `","amount":"12,50 €","category":"Freizeit","date":"2026-01-02"}`)
		if status != 201 || monthKey != "2026-01" || category != want {
			t.Errorf("%s: got %d, %q, %q, want category %q", name, status, monthKey, category, want)
		}
	}
	for _, invalid := range []string{`{`, `{"name":"x","amount":"1"} {}`, `{"name":"x","amount":"0"}`, `{"name":"","amount":"1"}`, `{"name":"x","amount":"1","date":"2026-02-30"}`, `{"name":"x","amount":"1","other":1}`} {
		if status, _, _ := send(invalid); status != 400 {
			t.Errorf("%s returned %d, want 400", invalid, status)
		}
	}
	month = state().Months["2026-01"]
	if len(month.Budgets[0].Expenses) != 2 || len(month.StandardExpenses) != 2 {
		t.Fatalf("API expenses in wrong lists: %+v", month)
	}

	// Editing and deleting entries keeps the expenses of remaining categories.
	mappings := before.APIMappings
	post(200, "/settings", url.Values{
		"income":   {"2000"},
		"fixed_id": {month.FixedCosts[0].ID}, "fixed_name": {"Warmmiete"}, "fixed_amount": {"900"},
		"delete_fixed_id": {month.FixedCosts[1].ID}, "delete_budget_id": {month.Budgets[1].ID},
		"budget_id": {month.Budgets[0].ID}, "budget_name": {"Lebensmittel"}, "budget_amount": {"350"},
		"mapping_id": {mappings[0].ID}, "mapping_category": {"Lebensmittel"}, "mapping_pattern": {"edeka"},
		"delete_mapping_id": {mappings[1].ID},
	})
	got := state()
	month = got.Months["2026-01"]
	if len(month.FixedCosts) != 1 || month.FixedCosts[0].Name != "Warmmiete" || month.FixedCosts[0].Amount != 900 {
		t.Fatalf("wrong fixed costs: %+v", month.FixedCosts)
	}
	if len(month.Budgets) != 1 || month.Budgets[0].Name != "Lebensmittel" || month.Budgets[0].Amount != 350 || len(month.Budgets[0].Expenses) != 2 {
		t.Fatalf("wrong categories: %+v", month.Budgets)
	}
	if len(got.APIMappings) != 1 || got.APIMappings[0].Category != "Lebensmittel" || !reflect.DeepEqual(got.APIMappings[0].Names, []string{"edeka"}) {
		t.Fatalf("wrong mappings: %+v", got.APIMappings)
	}

	// A revoked key is rejected.
	post(200, "/settings/api-key/revoke", nil)
	if status, _, _ := send(`{"name":"x","amount":"1"}`); status != 401 {
		t.Fatalf("revoked key returned %d", status)
	}
}
