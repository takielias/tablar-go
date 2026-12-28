// The example app shows every part of tablar-go. Start it with
// scripts/demo.sh. It has no database and keeps nothing on disk.
package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"html/template"
	"io/fs"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/lang"
	"go.laravel.com/pagination"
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
	os.Setenv("APP_KEY", "base64:"+base64.StdEncoding.EncodeToString(key))
	os.Setenv("APP_NAME", "Tablar example")
	os.Setenv("APP_DEBUG", "false") // so that errors show their page and not the details

	laravel.Run(options())
}

func options() laravel.Options {
	views, err := fs.Sub(files, "views")
	if err != nil {
		panic(err)
	}

	return laravel.Options{
		Packages: []laravel.Package{tablar.New(configure)},
		Views:    views,
		Users:    []laravel.UserProvider{laravel.Users[User](users{})},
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
		*User
		Now bool
	}

	return template.FuncMap{"people": func() []person {
		var list []person
		for _, user := range people {
			list = append(list, person{user, auth.ID(ctx) == user.Email})
		}

		return list
	}}
}

func routes(route *routing.Router, _ *config.Config) {
	route.Get("/", func(*web.Request) *web.Response { return web.View("home", nil) }).Name("home")
	route.Get("/users", showUsers).Name("users")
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
		user, err := users{}.Find(r, r.PathValue("email"))
		if err != nil {
			return web.Abort(404)
		}
		if err := auth.Login(r, user, false); err != nil {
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

// showUsers makes up 195 users. With ?total= there are more or fewer.
func showUsers(r *web.Request) *web.Response {
	total := 195
	if r.URL.Query().Get("total") == "few" {
		total = 8
	}
	page := r.Page(10)
	var numbers []int
	for number := page.Offset() + 1; number <= min(total, page.Offset()+page.Size); number++ {
		numbers = append(numbers, number)
	}

	return web.View("users", map[string]any{"Users": pagination.New(numbers, total, page).WithQueryString()})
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

// User is a member or an admin.
type User struct {
	Name, Email string
	Admin       bool
}

// Role describes what the user may do.
func (u User) Role() string {
	if u.Admin {
		return "admin"
	}

	return "member"
}

func (u User) AuthIdentifier() string    { return u.Email }
func (u User) AuthPassword() string      { return "" }
func (u User) AuthRememberToken() string { return "" }

var people = []*User{
	{Name: "Ada Lovelace", Email: "ada@example.com"},
	{Name: "Grace Hopper", Email: "grace@example.com", Admin: true},
}

type users struct{}

func (users) Find(_ context.Context, id string) (*User, error) {
	for _, user := range people {
		if user.Email == id {
			return user, nil
		}
	}

	return nil, auth.ErrUserNotFound
}

func (u users) FindForLogin(ctx context.Context, login string) (*User, error) {
	return u.Find(ctx, login)
}
func (u users) FindByEmail(ctx context.Context, email string) (*User, error) {
	return u.Find(ctx, email)
}
func (users) UpdatePassword(context.Context, *User, string) error      { return nil }
func (users) UpdateRememberToken(context.Context, *User, string) error { return nil }
