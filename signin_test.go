package tablar_test

import (
	"testing"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

// routesNamed adds a route for each name.
func routesNamed(names ...string) func(route *routing.Router) {
	return func(route *routing.Router) {
		for _, name := range names {
			route.Get("/go/"+name, func(*web.Request) *web.Response { return nil }).Name(name)
		}
	}
}

func TestSignInPage(t *testing.T) {
	views := map[string]string{"login.html": `{{template "tablar::auth.login" .}}{{define "below"}}<p>Ask Ada for an account</p>{{end}}`}
	client := start(t, testapp.Options{Views: views, Web: routesNamed("login")}, func(c *tablar.Config) {
		c.Brand = tablar.Brand{Name: "Shop", URL: "/", Logo: "/logo.svg", DarkLogo: "/dark.svg"}
		c.BodyClass = "shop"
	})

	html := client.Get("/login").AssertOK().Body
	has(t, html, "<title>Sign in", `tablar.css`, `<body class="border-top-wide border-primary d-flex flex-column shop">`, `<main class="page page-center">`,
		`src="http://example.com/logo.svg"`, "hide-theme-dark", `src="http://example.com/dark.svg"`, "hide-theme-light",
		`<form action="http://example.com/go/login" method="post" novalidate>`, `<input type="hidden" name="_token" value="`,
		`<input type="email" class="form-control" id="email" name="email" value="" autocomplete="username" required autofocus>`,
		`<input type="password" class="form-control" id="password" name="password" autocomplete="current-password" required>`,
		`name="remember" value="1">`, "Ask Ada for an account", "tablar.js")
	hasNot(t, html, "navbar-toggler", "Skip to content", "Forgot password?", "Sign up", "role=\"alert\"", "style=")
}

func TestSignInPageLinksToWhatTheAppHas(t *testing.T) {
	client := start(t, testapp.Options{
		Views: map[string]string{"login.html": `{{template "tablar::auth.login" .}}`}, Web: routesNamed("login", "register", "password.request"),
	})
	has(t, client.Get("/login").AssertOK().Body, `<a href="http://example.com/go/password.request">Forgot password?</a>`, `href="http://example.com/go/register">Sign up</a>`)
}

func TestVerifyEmailPage(t *testing.T) {
	client := start(t, testapp.Options{
		Views: map[string]string{"verify.html": `{{template "tablar::auth.verify-email" .}}`},
		Data:  map[string]any{"Email": "<ada>@example.com"},
		Web:   routesNamed("logout", "verification.send"),
	})
	has(t, client.Get("/verify").AssertOK().Body, "our email to &lt;ada&gt;@example.com.",
		`action="http://example.com/go/verification.send" method="post"`, `name="_token"`, "Send again",
		`action="http://example.com/go/logout" method="post"`, `name="_token"`, "Log Out")
}

func TestPageWithoutNavigationShowsMessages(t *testing.T) {
	client := start(t, testapp.Options{Views: map[string]string{"own.html": `{{template "tablar::auth.page" .}}{{define "content"}}<h1>Mine</h1>{{end}}`}})
	has(t, client.WithSession(map[string]any{"success": "It <worked>", "error": "It failed"}).Get("/own").AssertOK().Body,
		`role="status">It &lt;worked&gt;</div>`, `role="alert">It failed</div>`, "<h1>Mine</h1>")
}

func TestRegisterAndPasswordPages(t *testing.T) {
	client := start(t, testapp.Options{
		Views: map[string]string{
			"register.html": `{{template "tablar::auth.register" .}}`,
			"forgot.html":   `{{template "tablar::auth.forgot-password" .}}`,
			"reset.html":    `{{template "tablar::auth.reset-password" .}}`,
		},
		Data: map[string]any{"Token": "abc", "Email": "ada@example.com"},
		Web:  routesNamed("login", "register", "password.email", "password.update"),
	})
	has(t, client.Get("/register").AssertOK().Body, `action="http://example.com/go/register" method="post"`, `name="_token"`,
		`name="name" value="" autocomplete="name" required autofocus>`, `autocomplete="username"`,
		`name="password" autocomplete="new-password"`, `name="password_confirmation" autocomplete="new-password"`, "http://example.com/go/login")
	has(t, client.Get("/forgot").AssertOK().Body, `action="http://example.com/go/password.email" method="post"`, `name="_token"`,
		`name="email" value="" autocomplete="username" required autofocus>`, "http://example.com/go/login")
	has(t, client.Get("/reset").AssertOK().Body, `action="http://example.com/go/password.update" method="POST"`, `name="_token"`, `name="token" value="abc"`,
		`value="ada@example.com" autocomplete="username" readonly>`, `name="password" autocomplete="new-password" required autofocus>`)
}
