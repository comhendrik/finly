package web

import (
	"net/url"
	"strings"
	"testing"

	"finly/backend/domain"

	"finly/backend/services"

	"github.com/comhendrik/appkit/authtest"
)

func TestClosingAMonth(t *testing.T) {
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
	activate := func(month string) string {
		t.Helper()
		return post(200, "/settings/active-month", url.Values{"active_month": {month}})
	}
	closeForm := func(month, next, remaining, action string) url.Values {
		return url.Values{"month": {month}, "next": {next}, "remaining": {remaining}, "action": {action}}
	}
	const closingTitle = "<h1>Monatsabschluss</h1>"

	activate("2026-01")
	post(200, "/settings", url.Values{"income": {"1000"}, "new_fixed_name": {"Miete"}, "new_fixed_amount": {"500"}, "new_budget_name": {"Essen"}, "new_budget_amount": {"30"}})
	post(200, "/standard-expenses", url.Values{"name": {"Edeka"}, "amount": {"50.10"}, "date": {"2026-01-03"}})
	if body := activate("2026-02"); !strings.Contains(body, closingTitle) || !strings.Contains(body, "449,90 €") || !strings.Contains(body, "Edeka") {
		t.Fatal("closing page is missing or wrong")
	}
	if got := state().ActiveMonth; got != "2026-01" {
		t.Fatalf("month changed to %s before closing", got)
	}

	// Invalid and outdated forms change nothing.
	post(400, "/month/close", closeForm("2026-01", "2026-02", "449.90", "unknown"))
	if body := post(200, "/month/close", closeForm("2026-01", "2026-02", "500.00", "carry")); !strings.Contains(body, "inzwischen geändert") {
		t.Fatal("outdated balance was accepted")
	}
	post(200, "/month/close", closeForm("2026-01", "2025-12", "449.90", "carry"))
	if got := state(); got.ActiveMonth != "2026-01" || got.Months["2026-01"].Closing != nil {
		t.Fatalf("invalid closing was saved: %+v", got)
	}

	form := closeForm("2026-01", "2026-02", "449.90", "carry")
	form["expense_id"], form["expense_category"] = []string{state().Months["2026-01"].StandardExpenses[0].ID}, []string{"Essen"}
	if body := post(200, "/month/close", form); !strings.Contains(body, "+ 449,90 € Übertrag") || !strings.Contains(body, "949,90 <small>") {
		t.Fatal("overview does not show the carryover")
	}
	post(200, "/month/close", form) // sent twice
	got := state()
	january, february := got.Months["2026-01"], got.Months["2026-02"]
	if got.ActiveMonth != "2026-02" || len(january.StandardExpenses) != 0 || len(january.Budgets[0].Expenses) != 1 || february.Income != 1000 || len(february.Budgets) != 1 || len(february.Budgets[0].Expenses) != 0 {
		t.Fatalf("wrong state after closing: %+v", got)
	}

	// An unchanged closed month is not asked about again, a changed one is.
	activate("2026-01")
	if body := activate("2026-02"); strings.Contains(body, closingTitle) {
		t.Fatal("unchanged month has to be closed again")
	}
	activate("2026-01")
	post(200, "/standard-expenses", url.Values{"name": {"Rewe"}, "amount": {"49.90"}, "category": {"Essen"}})
	if body := activate("2026-02"); !strings.Contains(body, closingTitle) {
		t.Fatal("changed month is not closed again")
	}
	if body := post(200, "/month/close", closeForm("2026-01", "2026-02", "400.00", "carry")); !strings.Contains(body, "+ 400,00 € Übertrag") {
		t.Fatal("carryover was not replaced")
	}

	// Saved money is not available in the next month, but counts as saved.
	if body := post(200, "/month/close", closeForm("2026-02", "2026-03", "900.00", "save")); strings.Contains(body, "Übertrag") {
		t.Fatal("saved money was carried over")
	}
	if _, _, body := request(t, client, "GET", base+"/?tab=analytics", nil); !strings.Contains(body, "900,00 € zurückgelegt") || !strings.Contains(body, `{"key":"2026-01","income":1000,"expenses":600,"surplus":400}`) {
		t.Fatalf("wrong statistics")
	}

	// A deficit can be carried over but not saved.
	post(200, "/standard-expenses", url.Values{"name": {"Auto"}, "amount": {"600"}, "category": {"Essen"}})
	post(400, "/month/close", closeForm("2026-03", "2026-04", "-100.00", "save"))
	if body := post(200, "/month/close", closeForm("2026-03", "2026-04", "-100.00", "carry")); !strings.Contains(body, "− 100,00 € Übertrag") || !strings.Contains(body, "400,00 <small>") {
		t.Fatal("deficit was not carried over")
	}

	// The export contains the closings and can be imported again.
	_, _, export := request(t, client, "GET", base+"/account/export?from_month=2026-01&to_month=2026-04", nil)
	if strings.Count(export, `"next_month"`) != 3 {
		t.Fatalf("export lacks closings: %s", export)
	}
	if _, err := decodeExport(export); err != nil {
		t.Fatal(err)
	}
	if _, err := decodeExport(strings.Replace(export, `"action": "save"`, `"action": "x"`, 1)); err == nil {
		t.Fatal("invalid closing accepted")
	}
}

func decodeExport(contents string) (services.DataExport, error) {
	return services.DecodeDataExport(strings.NewReader(contents))
}
