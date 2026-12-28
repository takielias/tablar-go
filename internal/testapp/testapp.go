// Package testapp builds a small app for tests.
package testapp

import (
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Options describe an app. The zero value is an app without pages.
type Options struct {
	Packages []laravel.Package

	// Views are keyed by file name. GET /<name> shows the view <name>.html.
	Views map[string]string

	// Texts are the app's own Bengali translations.
	Texts map[string]string

	// Data is passed to each of these views.
	Data map[string]any

	// Web adds routes to those of the views.
	Web func(route *routing.Router)

	Middleware func(m *laravel.Middleware)

	// Env adds environment variables, or replaces those that Start sets.
	Env map[string]string
}

// New starts an app with the given views and packages.
func New(t testing.TB, views map[string]string, packages ...laravel.Package) *laraveltest.Client {
	t.Helper()

	return Start(t, Options{Views: views, Packages: packages})
}

// Start starts an app. Its users are [Ada] and [Grace], who is an admin.
//
// Debug mode is off, because Laravel would read the app's views from disk
// instead.
func Start(t testing.TB, options Options) *laraveltest.Client {
	t.Helper()

	env := map[string]string{"APP_DEBUG": "false", "APP_NAME": "Test app", "APP_URL": "http://example.com"}
	maps.Copy(env, options.Env)

	return laraveltest.New(t, Build(options), laraveltest.Env(env))
}

// Build returns the app's options, for a test that expects it not to start.
func Build(options Options) laravel.Options {
	files := fstest.MapFS{}
	for name, content := range options.Views {
		files[name] = &fstest.MapFile{Data: []byte(content)}
	}

	var translations fs.FS
	if options.Texts != nil {
		content, err := json.Marshal(options.Texts)
		if err != nil {
			panic(err)
		}
		translations = fstest.MapFS{"bn.json": {Data: content}}
	}

	return laravel.Options{
		Packages:     options.Packages,
		Views:        files,
		Translations: translations,
		Users:        []laravel.UserProvider{laravel.Users[User](users{})},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[User]{})
			if options.Middleware != nil {
				options.Middleware(m)
			}
		},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			if options.Web != nil {
				options.Web(route)
			}
			route.Get("/{view}", func(r *web.Request) *web.Response {
				name := r.PathValue("view")
				if _, ok := options.Views[name+".html"]; !ok {
					return web.Abort(404)
				}

				return web.View(name, options.Data)
			})
		}},
	}
}

// User is a user of a test app.
type User struct {
	Name, Email string
	Admin       bool
}

func (u User) AuthIdentifier() string    { return u.Email }
func (u User) AuthPassword() string      { return "" }
func (u User) AuthRememberToken() string { return "" }

// The users of a test app.
var (
	Ada   = &User{Name: "Ada King Lovelace", Email: "ada@example.com"}
	Grace = &User{Name: "Grace Hopper", Email: "grace@example.com", Admin: true}
)

type users struct{}

func (users) Find(_ context.Context, id string) (*User, error) {
	for _, user := range []*User{Ada, Grace} {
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
