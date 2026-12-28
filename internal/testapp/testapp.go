// Package testapp builds a small app for tests.
package testapp

import (
	"context"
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

// Start starts an app. Its users are of the type [User].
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

	return laravel.Options{
		Packages: options.Packages,
		Views:    files,
		Users:    []laravel.UserProvider{laravel.Users[User](noUsers{})},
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

// User is somebody who can be signed in with [laraveltest.Client.ActingAs].
type User struct {
	Name, Email string
}

func (u User) AuthIdentifier() string    { return u.Email }
func (u User) AuthPassword() string      { return "" }
func (u User) AuthRememberToken() string { return "" }

// noUsers is a user provider for tests that sign a user in directly.
type noUsers struct{}

func (noUsers) Find(context.Context, string) (*User, error)         { return nil, auth.ErrUserNotFound }
func (noUsers) FindForLogin(context.Context, string) (*User, error) { return nil, auth.ErrUserNotFound }
func (noUsers) FindByEmail(context.Context, string) (*User, error)  { return nil, auth.ErrUserNotFound }
func (noUsers) UpdatePassword(context.Context, *User, string) error { return nil }
func (noUsers) UpdateRememberToken(context.Context, *User, string) error {
	return nil
}
