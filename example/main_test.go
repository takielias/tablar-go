package main

import (
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
)

func TestEveryPageOpens(t *testing.T) {
	client := laraveltest.New(t, options(), laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	visitors := map[string]*laraveltest.Client{
		"guest": client.NewBrowser(), "member": client.NewBrowser().ActingAs(people[0]), "admin": client.NewBrowser().ActingAs(people[1]),
	}
	for path, status := range map[string]int{
		"/": 200, "/?layout=vertical&lang=bn": 200, "/users": 200, "/users?page=20": 200, "/users?total=few": 200,
		"/profile": 200, "/settings": 200, "/logo/light": 200,
		"/error/403": 403, "/error/404": 404, "/error/500": 500,
	} {
		for name, visitor := range visitors {
			if got := visitor.Get(path).Status; got != status {
				t.Errorf("%s gets status %d at %s, want %d", name, got, path, status)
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
