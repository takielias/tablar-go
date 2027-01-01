package main

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	tablar "github.com/takielias/tablar-go"
)

// start returns a visitor of the app, and its member and its admin.
func start(t *testing.T, base ...string) (*laraveltest.Client, []User) {
	t.Helper()
	client := laraveltest.New(t, options(strings.Join(base, "")), laraveltest.RefreshDatabase, laraveltest.Env(map[string]string{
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
	for _, name := range layoutNames() {
		html := browser.Get("/parts?layout=" + name).AssertOK().Body
		if !strings.Contains(html, `?layout=`+name+`" aria-current="true"`) {
			t.Errorf("the page doesn't say that the layout is %s", name)
		}
	}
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

func TestAnAdminEditsAUser(t *testing.T) {
	client, people := start(t)
	ada, grace := people[0], people[1]
	path := fmt.Sprintf("/users/%d", ada.ID)
	values := url.Values{"name": {"Ada King"}, "email": {"ada@example.com"}, "admin": {"1"}}

	member := client.NewBrowser().ActingAs(&ada)
	member.Get(path + "/edit").AssertForbidden()
	member.Put(path, values).AssertForbidden()
	if strings.Contains(member.Get("/users").Body, "/edit") {
		t.Error("a member sees links to edit users")
	}
	client.AssertDatabaseHas("users", db.Values{"name": "Ada Lovelace", "admin": false})

	admin := client.NewBrowser().ActingAs(&grace)
	admin.Get("/users/0/edit").AssertNotFound()
	admin.Put("/users/0", values).AssertNotFound()
	html := admin.From(path+"/edit").Put(path, url.Values{"name": {""}, "email": {"grace@example.com"}}).AssertRedirect(path + "/edit").Body
	if !strings.Contains(html, `id="name-error"`) || !strings.Contains(html, `id="email-error"`) {
		t.Error("the form doesn't show both mistakes")
	}
	admin.Put(path, values).AssertRedirect("/users").AssertSee("Ada King is saved.")
	client.AssertDatabaseHas("users", db.Values{"name": "Ada King", "admin": true})

	admin.Put(fmt.Sprintf("/users/%d", grace.ID), url.Values{"name": {"Grace"}, "email": {"grace@example.com"}, "admin": {"0"}})
	client.AssertDatabaseHas("users", db.Values{"name": "Grace", "admin": true})
}

func TestAnAdminDeletesAUser(t *testing.T) {
	client, people := start(t)
	ada, grace := people[0], people[1]
	path, own := fmt.Sprintf("/users/%d", ada.ID), fmt.Sprintf("/users/%d", grace.ID)

	client.NewBrowser().ActingAs(&ada).Delete(own).AssertForbidden()
	client.NewBrowser().Delete(own).AssertRedirect("/login")
	admin := client.NewBrowser().ActingAs(&grace)
	admin.Delete(own).AssertForbidden()
	if strings.Contains(admin.Get(own+"/edit").Body, "Delete") {
		t.Error("admins are offered to delete themselves")
	}
	client.AssertDatabaseHas("users", db.Values{"id": grace.ID})

	admin.Get(path + "/edit").AssertSee("Delete Ada Lovelace?")
	admin.Delete(path).AssertRedirect("/users").AssertSee("Ada Lovelace is deleted.")
	client.AssertDatabaseMissing("users", db.Values{"id": ada.ID})
	admin.Delete(path).AssertNotFound()
}

func TestTheAppWorksBelowAPath(t *testing.T) {
	client, _ := start(t, "/shop")
	client.Get("/shop/users").AssertRedirect("/shop/login")
	client.Post("/shop/login", url.Values{"email": {"grace@example.com"}, "password": {"password"}}).AssertRedirect("/shop/users")
	client.Get("/users").AssertNotFound()
	for _, path := range []string{"/shop", "/shop/users", "/shop/", "/shop/parts", "/shop/error/404", "/shop/nothing/here"} {
		html := client.Get(path).Body
		for _, link := range regexp.MustCompile(`(?:href|src|action)="http://[^/"]*(/[^"?]*)`).FindAllStringSubmatch(html, -1) {
			if !strings.HasPrefix(link[1], "/shop") && !strings.HasPrefix(link[1], "/vendor/tablar/") {
				t.Errorf("%s has a link to %s", path, link[1])
			}
		}
		if !strings.Contains(html, "Billing") {
			t.Errorf("%s doesn't show the menu of an admin", path)
		}
	}
	if html := client.Get("/shop/users").Body; !strings.Contains(html, `/shop/users" aria-current="page"`) {
		t.Error("no item of the menu is active")
	}
}
