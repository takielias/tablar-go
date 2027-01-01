// The example app shows every part of tablar-go. Start it with
// scripts/demo.sh, which also creates its SQLite database.
package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"html/template"
	"io/fs"
	"os"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	tablar "github.com/takielias/tablar-go"
)

//go:embed views
var files embed.FS

func main() {
	key := make([]byte, 32)
	rand.Read(key)
	for name, value := range map[string]string{
		"APP_ENV":      "local",
		"APP_KEY":      "base64:" + base64.StdEncoding.EncodeToString(key),
		"APP_NAME":     "Tablar example",
		"APP_DEBUG":    "false", // so that errors show their page and not the details
		"DATABASE_URL": "sqlite:database.sqlite",
	} {
		if _, set := os.LookupEnv(name); !set {
			os.Setenv(name, value)
		}
	}

	laravel.Run(options(os.Getenv("EXAMPLE_PATH")))
}

// options returns the app. All of its pages are below base, such as "/shop", or
// at the root when base is empty.
func options(base string) laravel.Options {
	views, err := fs.Sub(files, "views")
	if err != nil {
		panic(err)
	}

	return laravel.Options{
		Packages:   []laravel.Package{tablar.New(func(c *tablar.Config) { configure(c, base) })},
		Views:      views,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations,
		Seeders:    seeders,
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[User]{}, web.MiddlewareFunc(applyChoices))
		},
		Register: changeMenu,
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Prefix(base).Group(routes)
		}},
		ViewFuncs: func(context.Context) template.FuncMap {
			return template.FuncMap{
				"manageApp":  func() auth.Ability[User] { return manageApp },
				"deleteUser": deleteUser,
			}
		},
	}
}

func configure(c *tablar.Config, base string) {
	c.Menu = menu(base)
	c.Brand.URL, c.Brand.Logo, c.Brand.DarkLogo = base+"/", base+"/logo/light", base+"/logo/dark"
	c.TopbarTheme = tablar.Theme(os.Getenv("EXAMPLE_TOPBAR"))
	c.StickyTop = os.Getenv("EXAMPLE_STICKY") != ""
	c.Version = "Example v1.0"
	c.HeaderButtons = []tablar.Button{
		{Text: "Source code", URL: "https://github.com/takielias/tablar-go", Icon: "ti ti-brand-github"},
	}
	c.FooterButtons = c.HeaderButtons
	c.User = func(ctx context.Context) tablar.UserInfo {
		user := auth.User[User](ctx)

		return tablar.UserInfo{Name: user.Name, Subtitle: user.Role()}
	}
}

type layout struct{ Name, Text string }

// layouts are all there are. The first is the default.
var layouts = []layout{
	{string(tablar.LayoutHorizontal), "Menu at the top"},
	{string(tablar.LayoutBoxed), "Top, in a box"},
	{string(tablar.LayoutFluid), "Top, full width"},
	{string(tablar.LayoutNavbarSticky), "Top, always in view"},
	{string(tablar.LayoutCondensed), "Top, in one bar"},
	{string(tablar.LayoutNavbarOverlap), "Top, behind the page"},
	{string(tablar.LayoutVertical), "Menu at the side"},
	{string(tablar.LayoutFluidVertical), "Side, full width"},
	{string(tablar.LayoutVerticalRight), "Side, on the right"},
	{string(tablar.LayoutVerticalTransparent), "Side, without a background"},
	{string(tablar.LayoutCombo), "Side and top"},
}

func layoutNames() []string {
	var names []string
	for _, layout := range layouts {
		names = append(names, layout.Name)
	}

	return names
}

// applyChoices shows the page in the layout and the language that the visitor
// chose with ?layout= or ?lang= on this page or an earlier one.
func applyChoices(r *web.Request, next web.Next) *web.Response {
	choice := func(name string, options ...string) string {
		for _, option := range options {
			if r.URL.Query().Get(name) == option {
				r.Session().Put(name, option)
			}
		}

		return r.Session().ValueOr(name, options[0])
	}
	tablar.UseLayout(r, tablar.Layout(choice("layout", layoutNames()...)))

	return next(r.WithContext(lang.WithLocale(r, choice("lang", "en", "bn"))))
}

func routes(route *routing.Router) {
	route.Get("/parts", func(r *web.Request) *web.Response {
		return web.View("parts", map[string]any{"Layouts": layouts, "Layout": r.Session().ValueOr("layout", "")})
	}).Name("parts")
	route.Get("/logo/{theme}", logo)
	route.Post("/logout", signOut).Name("logout")
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", func(*web.Request) *web.Response { return web.View("login", nil) }).Name("login")
		route.Post("/login", signIn)
	})

	// The menu hides these from guests, but only this middleware keeps guests
	// out of the pages.
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", showDashboard).Name("dashboard")
		route.Get("/users", listUsers).Name("users.index")
		route.Get("/users/{user}/edit", editUser).Name("users.edit")
		route.Put("/users/{user}", updateUser).Name("users.update")
		route.Delete("/users/{user}", destroyUser).Name("users.destroy")
		route.Get("/reports/{name}", page("Report")).Name("reports")
		route.Get("/from-code", page("Added from code")).Name("code")
		route.Get("/profile", page("Profile")).Name("profile")
		route.Get("/settings", page("Settings")).Name("settings")
		route.Get("/admin/{name}", func(r *web.Request) *web.Response {
			if err := auth.Authorize(r, manageApp); err != nil {
				return web.Fail(err)
			}

			return page("Only for admins")(r)
		}).Name("admin")
	})

	route.Post("/alert/{kind}", showAlert).Name("alert")
	route.Get("/error/{status}", func(r *web.Request) *web.Response {
		if r.PathValue("status") == "500" {
			return web.Abort(500)
		}

		return web.Abort(404)
	}).Name("error")

	// Without this, the page for an unknown address wouldn't know who is signed
	// in, and would show the menu of a guest.
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(404) })
}

func showDashboard(r *web.Request) *web.Response {
	type number struct {
		Title string
		Value int
	}
	users := model.Query[User]()
	all, err := users.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	admins, err := users.WhereEq("admin", true).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	recent, err := users.WhereGt("created_at", time.Now().AddDate(0, 0, -30)).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	newest, err := users.Latest("created_at").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("dashboard", map[string]any{
		"Numbers": []number{{"Users", all}, {"Admins", admins}, {"Joined in the last 30 days", recent}},
		"Newest":  newest,
	})
}

func page(title string) web.Handler {
	return func(*web.Request) *web.Response {
		return web.View("page", map[string]any{"Title": title})
	}
}

func showAlert(r *web.Request) *web.Response {
	texts := map[string]string{
		"message": "This app is an example.",
		"success": "The user is saved.",
		"warning": "The disk is nearly full.",
		"error":   "The email could not be sent.",
	}
	back := web.Back()
	switch kind := r.PathValue("kind"); kind {
	case "all":
		for key, text := range texts {
			back = back.With(key, text)
		}
	case "form":
		var form validation.Errors
		form.Add("name", "The name is required.")
		form.Add("email", "The email must be a valid email address.")

		return web.InvalidErrors(form)
	default:
		text, ok := texts[kind]
		if !ok {
			return web.Abort(404)
		}
		back = back.With(kind, text)
	}

	return back
}

func logo(r *web.Request) *web.Response {
	color := "#182433"
	if r.PathValue("theme") == "dark" {
		color = "#ffffff"
	}

	return web.HTML(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="32" viewBox="0 0 120 32">`+
		`<rect y="2" width="28" height="28" rx="6" fill="#066fd1"/><path d="M8 11h12M14 11v11" stroke="#fff" stroke-width="3" fill="none"/>`+
		`<text x="38" y="22" font-family="sans-serif" font-size="18" font-weight="600" fill="`+color+`">Example</text></svg>`).
		WithHeader("Content-Type", "image/svg+xml")
}
