package tablar_test

import (
	"context"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

func describe(c *tablar.Config) {
	c.User = func(ctx context.Context) tablar.UserInfo {
		user := auth.User[testapp.User](ctx)

		return tablar.UserInfo{Name: user.Name, Subtitle: user.Email}
	}
}

func accountRoutes(route *routing.Router) {
	ok := func(*web.Request) *web.Response { return web.Text("ok") }
	route.Get("/me/profile", ok).Name("profile")
	route.Get("/me/settings", ok).Name("settings")
	route.Post("/login", func(r *web.Request) *web.Response {
		if err := auth.Login(r, testapp.Ada, false); err != nil {
			return web.Fail(err)
		}

		return web.Redirect("/page")
	})
	route.Post("/me/logout", func(r *web.Request) *web.Response {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}

		return web.Redirect("/page")
	}).Name("logout")
}

func TestUserMenu(t *testing.T) {
	menu := func(t *testing.T, web func(*routing.Router), configure ...func(*tablar.Config)) string {
		t.Helper()

		return start(t, testapp.Options{Web: web}, configure...).ActingAs(testapp.Ada).Get("/page").AssertOK().Body
	}

	t.Run("guest", func(t *testing.T) {
		html := start(t, testapp.Options{Web: accountRoutes}, func(c *tablar.Config) {
			c.User = func(context.Context) tablar.UserInfo { panic("called for a guest") }
		}).Get("/page").AssertOK().Body
		hasNot(t, html, "Open user menu", "<form")
		has(t, html, `data-bs-theme-value="dark"`)
	})
	t.Run("complete", func(t *testing.T) {
		has(t, menu(t, accountRoutes, describe),
			`<span class="visually-hidden">Open user menu</span>`, `<span class="avatar" aria-hidden="true">AL</span>`,
			`<span class="d-block">Ada King Lovelace</span>`, "ada@example.com",
			`<a href="http://example.com/me/profile" class="dropdown-item">`, "Profile</a>",
			`<a href="http://example.com/me/settings" class="dropdown-item">`, "Settings</a>", "dropdown-divider",
			`<form action="http://example.com/me/logout" method="POST">`, `name="_token"`, `<button type="submit"`, "Log Out")
	})
	t.Run("without description and routes", func(t *testing.T) {
		html := menu(t, nil)
		has(t, html, `<span class="avatar" aria-hidden="true"><i class="ti ti-user"></i></span>`)
		hasNot(t, html, "dropdown-item", "dropdown-divider", "<form")
	})
	t.Run("own addresses", func(t *testing.T) {
		html := menu(t, accountRoutes, func(c *tablar.Config) {
			c.UserLinks = tablar.UserLinks{Profile: "/account", Settings: "https://id.example.org/me", Logout: ""}
		})
		has(t, html, `href="http://example.com/account"`, `href="https://id.example.org/me"`)
		hasNot(t, html, "<form", "dropdown-divider")
	})
	t.Run("picture", func(t *testing.T) {
		html := menu(t, nil, func(c *tablar.Config) {
			c.User = func(context.Context) tablar.UserInfo { return tablar.UserInfo{Name: "Ada", AvatarURL: "/ada.png"} }
		})
		has(t, html, `<img src="http://example.com/ada.png" alt="" class="avatar">`, `<span class="d-block">Ada</span>`)
	})
	t.Run("hostile user", func(t *testing.T) {
		hasNot(t, menu(t, nil, func(c *tablar.Config) {
			c.User = func(context.Context) tablar.UserInfo {
				return tablar.UserInfo{Name: "<b>x</b>", Subtitle: "<b>y</b>", AvatarURL: `"><b>z</b>`}
			}
			c.UserLinks.Profile = "javascript:alert(1)"
		}), "<b>", `"javascript:`)
	})
	t.Run("unknown route", func(t *testing.T) {
		client := start(t, testapp.Options{}, func(c *tablar.Config) { c.UserLinks.Profile = "acount" })
		if status := client.Get("/page").Status; status != 200 {
			t.Errorf("a guest gets status %d", status)
		}
		if status := client.ActingAs(testapp.Ada).Get("/page").Status; status != 500 {
			t.Errorf("a link to a route that doesn't exist gives status %d", status)
		}
	})
}

func TestInitials(t *testing.T) {
	for name, want := range map[string]string{
		"": "", " ": "", "ada": "A", "Ada Lovelace": "AL", " ada  king lovelace ": "AL", "élan": "É", "তাকি ইলিয়াস": "তই",
	} {
		if got := (tablar.UserInfo{Name: name}).Initials(); got != want {
			t.Errorf("initials of %q are %q, want %q", name, got, want)
		}
	}
}

// Signs out the way a browser does, with the form and token of the page.
func TestLogout(t *testing.T) {
	browser := start(t, testapp.Options{Web: accountRoutes}, describe).NewBrowser().WithoutRedirects()
	browser.Post("/login", nil)
	// Newer browsers send this header, and Laravel then doesn't need the token.
	browser = browser.WithHeader("Sec-Fetch-Site", "")
	html := browser.Get("/page").AssertOK().Body

	form := regexp.MustCompile(`(?s)<form action="([^"]*)" method="POST">.*?name="_token" value="([^"]*)"`).FindStringSubmatch(html)
	if form == nil || form[2] == "" {
		t.Fatalf("no sign-out form with a token in:\n%s", html)
	}
	post := func(token string) *webtest.Response {
		return browser.Post(strings.TrimPrefix(form[1], "http://example.com"), url.Values{"_token": {token}})
	}
	if status := post("wrong").Status; status != 403 && status != 419 {
		t.Errorf("a wrong token gives status %d", status)
	}
	has(t, browser.Get("/page").Body, "Open user menu")
	if status := post(form[2]).Status; status != 302 {
		t.Errorf("signing out gives status %d", status)
	}
	hasNot(t, browser.Get("/page").AssertOK().Body, "Open user menu")
}

func TestHeaderInBothLayouts(t *testing.T) {
	buttons := func(c *tablar.Config) {
		c.HeaderButtons = []tablar.Button{{Text: "Source & more", URL: "https://example.com/source", Icon: "ti ti-code"}, {Text: "Help", URL: "/help"}}
	}
	vertical := func(c *tablar.Config) { c.Layout = tablar.LayoutVertical }

	html := start(t, testapp.Options{}, buttons).Get("/page").Body
	has(t, html, `<a href="https://example.com/source" class="btn" target="_blank" rel="noreferrer"><i class="ti ti-code icon me-1"></i>Source &amp; more</a>`,
		`<a href="http://example.com/help" class="btn" target="_blank" rel="noreferrer">Help</a>`, `data-bs-theme-value="dark"`)

	html = start(t, testapp.Options{}, buttons, vertical).ActingAs(testapp.Ada).Get("/page").Body
	has(t, html, "<aside", "Open user menu", "</aside>", `<header class="navbar navbar-expand-md d-none d-lg-flex`, "Source &amp; more", "Open user menu", "</header>")

	html = start(t, testapp.Options{}, buttons, vertical, func(c *tablar.Config) { c.SidebarHeader = false }).Get("/page").Body
	hasNot(t, html, "<header", "Source")
}

func TestFooter(t *testing.T) {
	hasNot(t, start(t, testapp.Options{}).Get("/page").Body, "<footer")

	html := start(t, testapp.Options{}, func(c *tablar.Config) { c.Version = "v1 <b>" }).Get("/page").Body
	has(t, html, "<p>Hello</p>", `<footer class="footer`, "v1 &lt;b&gt;", "</footer>")
	hasNot(t, html, "<a href=\"http://example.com/source")

	html = start(t, testapp.Options{}, func(c *tablar.Config) {
		c.FooterButtons = []tablar.Button{{Text: "Source", URL: "/source", Icon: "ti ti-code"}}
	}).Get("/page").Body
	has(t, html, "<footer", `<a href="http://example.com/source" target="_blank" class="link-secondary" rel="noopener"><i class="ti ti-code icon-inline me-1"></i>Source</a>`)
}
