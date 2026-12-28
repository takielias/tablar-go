package main

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	tablar "github.com/takielias/tablar-go"
)

// start returns a visitor of the app, and its member and its admin.
func start(t *testing.T) (*laraveltest.Client, []User) {
	t.Helper()
	client := laraveltest.New(t, options(), laraveltest.RefreshDatabase, laraveltest.Env(map[string]string{
		"APP_DEBUG": "false", "BCRYPT_ROUNDS": "4", "DATABASE_URL": "sqlite::memory:",
	})).Seed()
	people, err := model.Query[User]().WhereIn("email", []string{"ada@example.com", "grace@example.com"}).OrderBy("name").Get(client.Context())
	if err != nil || len(people) != 2 {
		t.Fatal(people, err)
	}

	return client, people
}

func TestEveryPageOpens(t *testing.T) {
	client, people := start(t)
	visitors := map[string]*laraveltest.Client{
		"guest": client.NewBrowser(), "member": client.NewBrowser().ActingAs(&people[0]), "admin": client.NewBrowser().ActingAs(&people[1]),
	}
	for path, want := range map[string]struct{ guest, member, admin int }{
		"/login": {200, 302, 302}, "/parts": {200, 200, 200}, "/parts?layout=vertical&lang=bn": {200, 200, 200}, "/logo/light": {200, 200, 200},
		"/": {302, 200, 200}, "/users": {302, 200, 200}, "/users?page=5": {302, 200, 200}, "/reports/month": {302, 200, 200},
		"/from-code": {302, 200, 200}, "/profile": {302, 200, 200}, "/settings": {302, 200, 200}, "/admin/team": {302, 403, 200},
		"/error/404": {404, 404, 404}, "/nothing/here": {404, 404, 404}, "/error/500": {500, 500, 500},
	} {
		for name, want := range map[string]int{"guest": want.guest, "member": want.member, "admin": want.admin} {
			if got := visitors[name].WithoutRedirects().Get(path).Status; got != want {
				t.Errorf("%s gets status %d at %s, want %d", name, got, path, want)
			}
		}
	}

	browser := client.NewBrowser()
	for _, kind := range []string{"message", "success", "warning", "error", "form", "all"} {
		if html := browser.From("/parts").Post("/alert/"+kind, nil).Body; !strings.Contains(html, `role="alert"`) {
			t.Errorf("no alert after %s", kind)
		}
	}
}

func TestSigningIn(t *testing.T) {
	client, _ := start(t)
	client.Get("/users").AssertRedirect("/login")
	html := client.From("/login").Post("/login", url.Values{"email": {"ada@example.com"}, "password": {"wrong"}}).AssertRedirect("/login").Body
	if !strings.Contains(html, `id="email-error"`) || !strings.Contains(html, `value="ada@example.com"`) {
		t.Error("the form doesn't show the mistake and the email address")
	}
	client.Post("/login", url.Values{"email": {"Ada@Example.com"}, "password": {"password"}}).AssertRedirect("/users")
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/users").AssertRedirect("/login")
}

func TestVisitorsSeeTheirOwnMenu(t *testing.T) {
	client, people := start(t)
	if err := tablar.CheckMenu(auth.WithUser(client.Context(), &people[1])); err != nil {
		t.Error(err)
	}
	for _, person := range people {
		client.Post("/logout", nil)
		client.Post("/login", url.Values{"email": {person.Email}, "password": {"password"}})
		for _, path := range []string{"/", "/nothing/here"} {
			html := client.Get(path).Body
			if !strings.Contains(html, "For "+person.Name) || strings.Contains(html, "Billing") != person.Admin {
				t.Errorf("%s sees another menu at %s", person.Name, path)
			}
		}
	}
	client.Post("/logout", nil)
	if html := client.Get("/parts").Body; strings.Contains(html, "Billing") || strings.Contains(html, "For Ada") {
		t.Error("a guest sees the menu of a user")
	}
}
