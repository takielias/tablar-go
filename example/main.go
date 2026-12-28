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

	laravel.Run(options())
}

func options() laravel.Options {
	views, err := fs.Sub(files, "views")
	if err != nil {
		panic(err)
	}

	return laravel.Options{
		Packages:   []laravel.Package{tablar.New(configure)},
		Views:      views,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations,
		Seeders:    seeders,
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[User]{}, web.MiddlewareFunc(applyChoices))
		},
		Register:  changeMenu,
		Routes:    laravel.Routes{Web: routes},
		ViewFuncs: viewFuncs,
	}
}

func configure(c *tablar.Config) {
	c.Menu = menu
	c.Brand.Logo, c.Brand.DarkLogo = "/logo/light", "/logo/dark"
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
	tablar.UseLayout(r, tablar.Layout(choice("layout", "horizontal", "vertical")))

	return next(r.WithContext(lang.WithLocale(r, choice("lang", "en", "bn"))))
}

// viewFuncs gives switch.html the people to choose from.
func viewFuncs(ctx context.Context) template.FuncMap {
	type person struct {
		User
		Now bool
	}

	return template.FuncMap{"people": func() ([]person, error) {
		users, err := model.Query[User]().WhereIn("email", []string{"grace@example.com", "ada@example.com"}).OrderBy("name").Get(ctx)
		var list []person
		for _, user := range users {
			list = append(list, person{user, auth.ID(ctx) == user.AuthIdentifier()})
		}

		return list, err
	}}
}

func routes(route *routing.Router, _ *config.Config) {
	route.Get("/", showDashboard).Name("dashboard")
	route.Get("/users", listUsers).Name("users.index")
	route.Get("/parts", func(*web.Request) *web.Response { return web.View("parts", nil) }).Name("parts")
	route.Get("/reports/{name}", page("Report")).Name("reports")
	route.Get("/from-code", page("Added from code")).Name("code")
	route.Get("/admin/{name}", func(r *web.Request) *web.Response {
		if err := auth.Authorize(r, manageApp); err != nil {
			return web.Fail(err)
		}

		return page("Only for admins")(r)
	}).Name("admin")
	route.Get("/profile", page("Profile")).Name("profile")
	route.Get("/settings", page("Settings")).Name("settings")
	route.Get("/logo/{theme}", logo)

	route.Post("/login/{email}", func(r *web.Request) *web.Response {
		user, err := model.Query[User]().WhereEq("email", r.PathValue("email")).First(r)
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Login(r, &user, false); err != nil {
			return web.Fail(err)
		}

		return web.Back()
	})
	route.Post("/logout", func(r *web.Request) *web.Response {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}

		return web.Back()
	}).Name("logout")

	route.Post("/alert/{kind}", showAlert)
	route.Get("/error/500", func(*web.Request) *web.Response { return web.Abort(500) })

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
		"message": "The example app keeps nothing on disk.",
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
