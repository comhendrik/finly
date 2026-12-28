package web

import (
	"net/url"
	"strings"
	"testing"

	"finly/backend/domain"

	"github.com/comhendrik/appkit/authtest"
)

func TestGermanMoney(t *testing.T) {
	for value, want := range map[float64]string{
		0: "0,00", 5: "5,00", 999.999: "1.000,00", 1234.5: "1.234,50", 1234567.89: "1.234.567,89",
		-0.001: "0,00", -120: "-120,00", -1234.5: "-1.234,50",
	} {
		if got := germanMoney(value); got != want {
			t.Errorf("germanMoney(%v) = %q, want %q", value, got, want)
		}
	}
}

func TestExpensesAndCategoriesAcrossMonths(t *testing.T) {
	app, fake, base := setupLoginTest(t)
	fake.SetUser(authtest.User{Subject: "sub-1", Username: "neu"})
	client := browser()
	request(t, client, "GET", base+"/auth/login", nil)
	post := func(want int, path string, form url.Values) {
		t.Helper()
		if status, _, body := request(t, client, "POST", base+path, form); status != want {
			t.Fatalf("%s returned %d, want %d: %s", path, status, want, body)
		}
	}
	month := func(key string) domain.MonthData {
		t.Helper()
		loaded, err := app.LoadAccount("neu")
		if err != nil {
			t.Fatal(err)
		}
		return loaded.State.Months[key]
	}

	post(200, "/settings/active-month", url.Values{"active_month": {"2026-01"}})
	post(200, "/settings", url.Values{"income": {"2500.00"}, "new_budget_name": {"Essen", "Freizeit"}, "new_budget_amount": {"300", ""}})
	post(200, "/standard-expenses", url.Values{"name": {"Edeka"}, "amount": {"12.5"}, "date": {"2026-01-03"}, "category": {"Essen"}})
	post(200, "/standard-expenses", url.Values{"name": {"Rewe"}, "amount": {"7"}, "date": {"2026-01-04"}, "category": {"Essen"}})
	food := month("2026-01").Budgets[0]
	if len(food.Expenses) != 2 || food.Expenses[0].Date != "2026-01-03" {
		t.Fatalf("expenses not saved with date: %+v", food)
	}

	path := "/expenses/" + food.Expenses[0].ID
	edit := func(name, amount, date, category string) url.Values {
		return url.Values{"name": {name}, "amount": {amount}, "date": {date}, "category": {category}}
	}
	post(200, path, edit("Edeka Markt", "1234.5", "2026-01-05", "Essen"))
	want := domain.Expense{ID: food.Expenses[0].ID, Name: "Edeka Markt", Amount: 1234.5, Date: "2026-01-05", Category: "Essen"}
	if got := month("2026-01").Budgets[0].Expenses; len(got) != 2 || got[0] != want {
		t.Fatalf("expense not edited in place: %+v", got)
	}
	for _, invalid := range []url.Values{
		edit("", "1", "2026-01-05", ""), edit("x", "0", "2026-01-05", ""), edit("x", "NaN", "2026-01-05", ""), edit("x", "Inf", "2026-01-05", ""),
		edit("x", "1", "2026-02-30", ""), edit("x", "1", "2026-01-05", "Unbekannt"),
	} {
		post(400, path, invalid)
	}
	post(404, "/expenses/unknown", edit("x", "1", "2026-01-05", ""))
	if got := month("2026-01").Budgets[0].Expenses[0]; got != want {
		t.Fatalf("invalid edit changed the expense: %+v", got)
	}

	// After renaming a category the form must still preselect it.
	post(200, "/settings", url.Values{"income": {"2500.00"}, "budget_id": {food.ID}, "budget_name": {"Lebensmittel"}, "budget_amount": {"300"}})
	_, _, body := request(t, client, "GET", base+"/", nil)
	if strings.Count(body, `<option value="Lebensmittel" selected>`) != 2 || !strings.Contains(body, "1.234,50 €") || !strings.Contains(body, "<small>05.01.2026</small>") || !strings.Contains(body, `value="1234.50"`) {
		t.Fatal("overview shows wrong categories or amounts")
	}

	if _, _, body := request(t, client, "GET", base+"/?tab=analytics&analytics_period=month", nil); !strings.Contains(body, "1.241,50 €") || !strings.Contains(body, "100,0 %") || !strings.Contains(body, `style="width: 100.0%"`) {
		t.Fatal("analytics shows wrong numbers")
	}
	if _, _, body := request(t, client, "GET", base+"/?tab=settings", nil); !strings.Contains(body, `value="2500.00"`) {
		t.Fatal("income input needs a plain number")
	}

	post(200, path, edit("Edeka Markt", "10", "2026-01-05", ""))
	january := month("2026-01")
	if len(january.Budgets[0].Expenses) != 1 || len(january.StandardExpenses) != 1 || january.StandardExpenses[0].Category != "" {
		t.Fatalf("expense not moved: %+v", january)
	}

	// A new month starts with the categories but without expenses.
	post(200, "/settings/active-month", url.Values{"active_month": {"2026-02"}, "skip_closing": {"yes"}})
	february := month("2026-02")
	if len(february.Budgets) != 2 || february.Budgets[0].Name != "Lebensmittel" || february.Budgets[0].Amount != 300 || len(february.Budgets[0].Expenses) != 0 || len(february.StandardExpenses) != 0 {
		t.Fatalf("categories not carried over: %+v", february)
	}
	post(200, "/standard-expenses", url.Values{"name": {"Aldi"}, "amount": {"3"}, "category": {"Lebensmittel"}})
	if got := month("2026-01").Budgets[0].Expenses; len(got) != 1 || got[0].Name != "Rewe" {
		t.Fatalf("new month changed the old one: %+v", got)
	}
	// Returning to an existing month keeps its own categories.
	post(200, "/settings", url.Values{"income": {"2500.00"}, "new_budget_name": {"Urlaub"}})
	post(200, "/settings/active-month", url.Values{"active_month": {"2026-01"}})
	if got := month("2026-01").Budgets; len(got) != 2 {
		t.Fatalf("existing month was overwritten: %+v", got)
	}
}
