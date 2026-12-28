package main

import (
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"

	tablar "github.com/takielias/tablar-go"
)

func TestEveryPageOpens(t *testing.T) {
	client := laraveltest.New(t, options(), laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	visitors := map[string]*laraveltest.Client{
		"guest": client.NewBrowser(), "member": client.NewBrowser().ActingAs(people[0]), "admin": client.NewBrowser().ActingAs(people[1]),
	}
	for path, status := range map[string]int{
		"/": 200, "/?layout=vertical&lang=bn": 200, "/users": 200, "/users?page=20": 200, "/users?total=few": 200,
		"/reports/month": 200, "/from-code": 200, "/profile": 200, "/settings": 200, "/logo/light": 200,
		"/admin/team": 403, "/error/404": 404, "/nothing/here": 404, "/error/500": 500,
	} {
		for name, visitor := range visitors {
			want := status
			if name == "admin" && path == "/admin/team" {
				want = 200
			}
			if got := visitor.Get(path).Status; got != want {
				t.Errorf("%s gets status %d at %s, want %d", name, got, path, want)
			}
		}
	}

	browser := client.NewBrowser()
	for _, kind := range []string{"message", "success", "warning", "error", "form", "all"} {
		if html := browser.From("/").Post("/alert/"+kind, nil).Body; !strings.Contains(html, `role="alert"`) {
			t.Errorf("no alert after %s", kind)
		}
	}
}

func TestVisitorsSeeTheirOwnMenu(t *testing.T) {
	client := laraveltest.New(t, options())
	if err := tablar.CheckMenu(auth.WithUser(client.Context(), people[1])); err != nil {
		t.Error(err)
	}
	for _, person := range people {
		client.Post("/login/"+person.Email, nil)
		for _, path := range []string{"/", "/nothing/here"} {
			html := client.Get(path).Body
			if !strings.Contains(html, "For "+person.Name) || strings.Contains(html, "Billing") != person.Admin {
				t.Errorf("%s sees another menu at %s", person.Name, path)
			}
		}
	}
	client.Post("/logout", nil)
	if html := client.Get("/").Body; strings.Contains(html, "Billing") || strings.Contains(html, "For Ada") {
		t.Error("a guest sees the menu of a user")
	}
}
