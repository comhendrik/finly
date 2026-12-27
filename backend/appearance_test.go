package backend

import (
	"net/url"
	"strings"
	"testing"
)

func TestAppearanceIsValidatedAndMerged(t *testing.T) {
	app, fake, base := setupLoginTest(t)
	fake.subject, fake.username = "sub-1", "neu"
	client := browser()
	expectPage := func(theme, accent string) {
		t.Helper()
		_, _, body := request(t, client, "GET", base+"/?tab=settings", nil)
		if !strings.Contains(body, `data-appearance="`+theme+`" data-accent="`+accent+`"`) ||
			!strings.Contains(body, `name="theme" value="`+theme+`" checked`) ||
			!strings.Contains(body, `name="accent" value="`+accent+`" checked`) {
			t.Fatalf("page does not show %s/%s", theme, accent)
		}
	}
	save := func(want int, form url.Values) {
		t.Helper()
		if status, _, _ := request(t, client, "POST", base+"/settings/appearance", form); status != want {
			t.Fatalf("%v returned %d, want %d", form, status, want)
		}
	}

	save(401, url.Values{"theme": {"dark"}})
	request(t, client, "GET", base+"/auth/login", nil)
	expectPage("system", "green")
	save(204, url.Values{"theme": {"dark"}})
	save(204, url.Values{"accent": {"blue"}})
	for _, form := range []url.Values{{}, {"theme": {"pink"}}, {"accent": {""}}, {"theme": {"light"}, "accent": {"unknown"}}} {
		save(400, form)
	}
	if err := app.load(); err != nil {
		t.Fatal(err)
	}
	expectPage("dark", "blue")
	if _, _, body := request(t, client, "POST", base+"/settings/api-key", nil); !strings.Contains(body, `data-appearance="dark" data-accent="blue"`) {
		t.Fatal("API key page ignores the appearance")
	}
}
