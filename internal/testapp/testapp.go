// Package testapp builds a small app for tests.
package testapp

import (
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// New starts an app with the given packages. The views are keyed by file name,
// and GET /<name> shows the view <name>.html.
//
// Debug mode is off, because Laravel would read the app's views from disk
// instead.
func New(t testing.TB, views map[string]string, packages ...laravel.Package) *laraveltest.Client {
	t.Helper()

	files := fstest.MapFS{}
	for name, content := range views {
		files[name] = &fstest.MapFile{Data: []byte(content)}
	}

	return laraveltest.New(t, laravel.Options{
		Packages: packages,
		Views:    files,
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/{view}", func(r *web.Request) *web.Response {
				return web.View(r.PathValue("view"), nil)
			})
		}},
	}, laraveltest.Env(map[string]string{
		"APP_DEBUG": "false",
		"APP_URL":   "http://example.com",
	}))
}
