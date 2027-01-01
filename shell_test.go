package tablar_test

import (
	"regexp"
	"strings"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/vite"
	"go.laravel.com/web"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

const simplePage = `{{template "tablar::page" .}}{{define "content"}}<p>Hello</p>{{end}}`

// start starts an app with one page, named page, and the given configuration.
func start(t *testing.T, options testapp.Options, configure ...func(*tablar.Config)) *laraveltest.Client {
	t.Helper()
	options.Packages = append(options.Packages, tablar.New(configure...))
	views := map[string]string{"page.html": simplePage}
	for name, view := range options.Views {
		views[name] = view
	}
	options.Views = views

	return testapp.Start(t, options)
}

// has checks that each text is in the HTML, in the given order.
func has(t *testing.T, html string, texts ...string) {
	t.Helper()
	rest := html
	for _, text := range texts {
		_, after, ok := strings.Cut(rest, text)
		if !ok {
			t.Errorf("missing, or in the wrong place: %s\nin:\n%s", text, html)

			return
		}
		rest = after
	}
}

func hasNot(t *testing.T, html string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(html, text) {
			t.Errorf("should not be there: %s\nin:\n%s", text, html)
		}
	}
}

func TestAPageNeedsNoConfiguration(t *testing.T) {
	html := start(t, testapp.Options{}).Get("/page").AssertOK().Body

	has(t, html,
		"<!doctype html>", `<html lang="en">`,
		`<meta name="csrf-token" content="`, "tablar.theme", "<title>Test app</title>",
		`<link rel="stylesheet" href="http://example.com/vendor/tablar/tablar.css?id=`,
		`<header class="navbar navbar-expand-md d-print-none">`, ">Test app</a>",
		`<div class="page-wrapper">`, "<p>Hello</p>",
		`<script type="module" src="http://example.com/vendor/tablar/tablar.js?id=`,
	)
	if strings.Contains(html, `content=""`) {
		t.Error("the page has no CSRF token")
	}
}

func TestLayouts(t *testing.T) {
	const top, side = `<header class="navbar navbar-expand-md`, `<aside class="navbar navbar-vertical navbar-expand-lg"`
	vertical := func(c *tablar.Config) { c.Layout = tablar.LayoutVertical }

	t.Run("from the configuration", func(t *testing.T) {
		html := start(t, testapp.Options{}, vertical).Get("/page").AssertOK().Body
		has(t, html, side, "<p>Hello</p>")
		hasNot(t, html, top+` d-print-none">`)
	})
	t.Run("from the environment", func(t *testing.T) {
		options := testapp.Options{Env: map[string]string{"TABLAR_LAYOUT": "vertical"}}
		has(t, start(t, options).Get("/page").AssertOK().Body, side)
	})
	t.Run("chosen by one page", func(t *testing.T) {
		client := start(t, testapp.Options{Web: func(route *routing.Router) {
			route.Get("/report/{layout}", func(r *web.Request) *web.Response {
				tablar.UseLayout(r, tablar.Layout(r.PathValue("layout")))

				return web.View("page", nil)
			})
		}}, vertical)

		var group sync.WaitGroup
		for range 20 {
			group.Go(func() { has(t, client.NewBrowser().Get("/report/horizontal").Body, top) })
			group.Go(func() { has(t, client.NewBrowser().Get("/page").Body, side) })
		}
		group.Wait()
	})
	t.Run("chosen by a view", func(t *testing.T) {
		client := start(t, testapp.Options{
			Views: map[string]string{
				"wide.html":  simplePage + `{{define "layout"}} fluid {{end}}`,
				"wrong.html": simplePage + `{{define "layout"}}vertcal{{end}}`,
			},
			Web: func(route *routing.Router) {
				route.Get("/both", func(r *web.Request) *web.Response {
					tablar.UseLayout(r, tablar.LayoutCombo)

					return web.View("wide", nil)
				})
			},
		}, vertical)
		for _, path := range []string{"/wide", "/both"} {
			html := client.Get(path).AssertOK().Body
			has(t, html, `<body class="layout-fluid">`, top, "<p>Hello</p>")
			hasNot(t, html, "<aside")
		}
		has(t, client.Get("/page").AssertOK().Body, side)
		if status := client.Get("/wrong").Status; status != 500 {
			t.Errorf("a view with an unknown layout has status %d", status)
		}
	})
}

func TestWrongConfigurationIsReported(t *testing.T) {
	for want, configure := range map[string]func(*tablar.Config){
		`there's no layout named "vertcal", choose one of: boxed, combo, condensed, fluid, fluid-vertical, horizontal, navbar-overlap, navbar-sticky, vertical, vertical-right, vertical-transparent`: func(c *tablar.Config) { c.Layout = "vertcal" },
		`SidebarTheme is "blue", want "light", "dark" or nothing`: func(c *tablar.Config) { c.SidebarTheme = "blue" },
		`TopbarTheme is "blue", want "light", "dark" or nothing`:  func(c *tablar.Config) { c.TopbarTheme = "blue" },
	} {
		options := testapp.Build(testapp.Options{Packages: []laravel.Package{tablar.New(configure)}})
		if _, err := laravel.New(options); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got error %v, want %s", err, want)
		}
	}

	client := start(t, testapp.Options{Web: func(route *routing.Router) {
		route.Get("/wrong/layout", func(r *web.Request) *web.Response {
			tablar.UseLayout(r, "vertcal")

			return web.View("page", nil)
		})
	}})
	if status := client.Get("/wrong/layout").Status; status != 500 {
		t.Errorf("a page with an unknown layout has status %d", status)
	}
}

func TestOptions(t *testing.T) {
	tests := map[string]struct {
		configure func(*tablar.Config)
		has       []string
		hasNot    []string
	}{
		"body class":        {func(c *tablar.Config) { c.BodyClass = "one two" }, []string{`<body class="one two">`}, nil},
		"no body class":     {func(*tablar.Config) {}, []string{"<body>"}, nil},
		"both body classes": {func(c *tablar.Config) { c.Layout = "boxed"; c.BodyClass = "one" }, []string{`<body class="layout-boxed one">`}, nil},
		"all sticky":        {func(c *tablar.Config) { c.Layout = "navbar-sticky" }, []string{`<div class="sticky-top"><header`}, nil},
		"sticky top":        {func(c *tablar.Config) { c.StickyTop = true }, []string{`<div class="sticky-on-phone"><header class="navbar navbar-expand-md d-print-none sticky-top"`}, nil},
		"sidebar like page": {func(c *tablar.Config) { c.Layout = "vertical" }, []string{`navbar-expand-lg">`}, nil},
		"dark sidebar":      {func(c *tablar.Config) { c.Layout = "vertical"; c.SidebarTheme = "dark" }, []string{`navbar-expand-lg" data-bs-theme="dark">`}, nil},
		"dark top bar": {
			func(c *tablar.Config) { c.TopbarTheme = "dark"; c.Brand.Logo, c.Brand.DarkLogo = "/a.svg", "/b.svg" },
			[]string{`d-print-none" data-bs-theme="dark">`, `<div class="navbar-expand-md" data-bs-theme="dark">`, "/b.svg"},
			[]string{"/a.svg"},
		},
		"dark bar beside the sidebar": {
			func(c *tablar.Config) { c.Layout = "vertical"; c.TopbarTheme = "dark" },
			[]string{`navbar-expand-lg">`, `d-lg-flex d-print-none" data-bs-theme="dark">`}, nil,
		},
		"one bar": {
			func(c *tablar.Config) { c.Layout = "condensed"; c.StickyTop = true },
			[]string{`<header class="navbar navbar-expand-xl d-print-none sticky-top">`, `id="navbar-menu"`, "</header>"},
			[]string{`<div class="navbar-expand-md"`, "data-bs-theme="},
		},
		"overlap is dark and not sticky": {
			func(c *tablar.Config) { c.Layout = "navbar-overlap"; c.StickyTop = true; c.TopbarTheme = "light" },
			[]string{`navbar-overlap" data-bs-theme="dark">`}, nil,
		},
		"clear sidebar":      {func(c *tablar.Config) { c.Layout = "vertical-transparent"; c.SidebarTheme = "dark" }, []string{`navbar-transparent">`}, []string{`data-bs-theme="dark"`}},
		"no sidebar header":  {func(c *tablar.Config) { c.Layout = "vertical"; c.SidebarHeader = false }, []string{"<aside"}, []string{"<header"}},
		"combo has a header": {func(c *tablar.Config) { c.Layout = "combo"; c.SidebarHeader = false }, []string{"<aside", "<header"}, nil},
		"brand name":         {func(c *tablar.Config) { c.Brand.Name = "A & B"; c.Brand.URL = "/admin" }, []string{`<a href="http://example.com/admin">A &amp; B</a>`}, []string{"<img"}},
		"logo":               {func(c *tablar.Config) { c.Brand.Logo = "/logo.svg" }, []string{`navbar-brand-autodark`, `<img src="http://example.com/logo.svg" alt="Test app"`}, []string{"navbar-brand-image hide-theme"}},
		"logo on other host": {func(c *tablar.Config) { c.Brand.Logo = "https://cdn.example.com/logo.svg" }, []string{`<img src="https://cdn.example.com/logo.svg"`}, nil},
		"two logos": {
			func(c *tablar.Config) { c.Brand.Logo = "/a.svg"; c.Brand.DarkLogo = "/b.svg" },
			[]string{`/a.svg" alt="Test app" height="32" class="navbar-brand-image hide-theme-dark"`, `/b.svg" alt="Test app" height="32" class="navbar-brand-image hide-theme-light"`},
			[]string{"navbar-brand-autodark"},
		},
		"two logos in a dark sidebar": {
			func(c *tablar.Config) {
				c.Layout, c.SidebarTheme = "vertical", "dark"
				c.Brand.Logo, c.Brand.DarkLogo = "/a.svg", "/b.svg"
			},
			[]string{"/b.svg"},
			[]string{"/a.svg", "navbar-brand-image hide-theme"},
		},
		"hostile text": {
			func(c *tablar.Config) {
				c.Brand = tablar.Brand{Name: `"><script>x</script>`, Logo: "javascript:alert(1)", URL: "javascript:alert(1)"}
				c.BodyClass = `"><script>x</script>`
			},
			nil,
			[]string{"<script>x", `"javascript:`},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			html := start(t, testapp.Options{}, test.configure).Get("/page").AssertOK().Body
			for _, text := range test.has {
				has(t, html, text)
			}
			hasNot(t, html, test.hasNot...)
		})
	}
}

func TestAPageFillsTheBlocks(t *testing.T) {
	client := start(t, testapp.Options{
		Views: map[string]string{
			"full.html": `{{template "tablar::page" .}}
				{{define "head"}}{{head .Title}}{{end}}
				{{define "styles"}}<style>.own{}</style>{{end}}
				{{define "header"}}<nav>own header</nav>{{end}}
				{{define "content"}}<h1>{{.Title}}</h1>{{end}}
				{{define "footer"}}<p>own footer</p>{{end}}
				{{define "scripts"}}<script nonce="{{cspNonce}}">own()</script>{{end}}`,
			"bare.html": `{{template "tablar::page" .}}{{define "header"}}{{""}}{{end}}`,
		},
		Data: map[string]any{"Title": "Users"},
	})

	has(t, client.Get("/full").AssertOK().Body,
		"<title>Users · Test app</title>", "tablar.css", "<style>.own{}</style>",
		"<nav>own header</nav>", "<h1>Users</h1>", "<p>own footer</p>", "tablar.js", "own()")
	hasNot(t, client.Get("/bare").AssertOK().Body, "<header", "<aside")
}

func TestAnAppReplacesViews(t *testing.T) {
	client := start(t, testapp.Options{Views: map[string]string{
		"vendor/tablar/partials/logo.html": `<b>own logo</b>`,
		"vendor/tablar/partials/menu.html": `<li>own menu</li>`,
	}})
	has(t, client.Get("/page").AssertOK().Body, "<b>own logo</b>", `<ul class="navbar-nav"><li>own menu</li></ul>`, "<p>Hello</p>")

	client = start(t, testapp.Options{Views: map[string]string{
		"vendor/tablar/page.html": `<main>{{render "content" .}}</main>{{define "content"}}{{end}}`,
	}})
	if html := client.Get("/page").AssertOK().Body; html != "<main><p>Hello</p></main>" {
		t.Errorf("got %q", html)
	}
}

// With a strict policy a browser runs only the scripts that have the nonce.
func TestEveryScriptHasTheNonce(t *testing.T) {
	client := start(t, testapp.Options{Middleware: func(m *laravel.Middleware) {
		m.Global.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
			return next(r.WithContext(vite.WithCSPNonce(r.Context(), "n0nce")))
		}))
	}})
	html := client.Get("/page").AssertOK().Body

	scripts := regexp.MustCompile(`<script[^>]*>`).FindAllString(html, -1)
	if len(scripts) < 2 {
		t.Errorf("found only %d scripts", len(scripts))
	}
	for _, script := range scripts {
		if !strings.Contains(script, `nonce="n0nce"`) {
			t.Errorf("no nonce on %s", script)
		}
	}
	if found := regexp.MustCompile(`\son[a-z]+=|javascript:`).FindString(html); found != "" {
		t.Errorf("a strict policy blocks inline code, but the page has %q", found)
	}
}

func TestViteEntriesLoadAfterTablar(t *testing.T) {
	html := start(t, testapp.Options{}, func(c *tablar.Config) {
		c.ViteEntries = []string{"resources/js/app.js"}
	}).Get("/page").AssertOK().Body

	// A test app has no Vite build, for which Laravel prints this comment.
	has(t, html, "tablar.css", "<!-- Vite manifest not found -->", "</head>")
}

// A URL without a route has no session and no signed-in user.
func TestAPageWithoutASession(t *testing.T) {
	client := start(t, testapp.Options{Views: map[string]string{
		"errors/404.html": `{{template "tablar::page" .}}{{define "content"}}<p>Nothing at {{.Status}}</p>{{end}}`,
	}}, func(c *tablar.Config) { c.Layout = tablar.LayoutVertical })

	response := client.Get("/no/such/page")
	if response.Status != 404 {
		t.Errorf("status is %d", response.Status)
	}
	has(t, response.Body, `<aside class="navbar navbar-vertical`, "<p>Nothing at 404</p>", "tablar.js")
}
