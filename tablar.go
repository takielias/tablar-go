// Package tablar gives a Laravel Go app the Tabler admin look.
//
// The import path ends in tablar-go, so name the package when you import it:
//
//	import tablar "github.com/takielias/tablar-go"
//
// Then list it in bootstrap/app.go:
//
//	Packages: []laravel.Package{
//		tablar.New(func(c *tablar.Config) {
//			c.Layout = tablar.LayoutVertical
//		}),
//	},
//
// A page uses the layout by filling its blocks:
//
//	{{template "tablar::page" .}}
//
//	{{define "head"}}{{head "Users"}}{{end}}
//
//	{{define "content"}}
//	<div class="page-body"><div class="container-xl">…</div></div>
//	{{end}}
//
// The app serves Tabler, Bootstrap and the Tabler icons at
// /vendor/tablar/tablar.css and /vendor/tablar/tablar.js. The script sets
// window.bootstrap, so an app must not load Bootstrap a second time.
package tablar

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"
	"go.laravel.com/web"

	"github.com/takielias/tablar-go/internal/scaffold"
	"github.com/takielias/tablar-go/pageassets"
)

//go:embed views
var views embed.FS

//go:embed lang/*.json
var translations embed.FS

// dist is built from assets/ with npm run build. Don't edit it by hand.
//
//go:embed dist
var dist embed.FS

// Tablar is the package an app installs. Create it with [New].
type Tablar struct {
	configure []func(*Config)
}

var _ laravel.Package = (*Tablar)(nil)

// New returns the package, ready for the app's list of packages. Each function
// may change the configuration, which starts with the defaults.
func New(configure ...func(*Config)) *Tablar {
	return &Tablar{configure: configure}
}

// Register adds the package to the app. Laravel calls it at startup.
func (t *Tablar) Register(app *laravel.Registrar) error {
	config := defaults(app)
	for _, change := range t.configure {
		change(&config)
	}
	if err := config.check(); err != nil {
		return err
	}

	menu := MenuFor(app)
	if err := menu.start(config.Menu); err != nil {
		return err
	}

	viewFiles, err := fs.Sub(views, "views")
	if err != nil {
		return err
	}
	assetFiles, err := fs.Sub(dist, "dist")
	if err != nil {
		return err
	}
	texts, err := fs.Sub(translations, "lang")
	if err != nil {
		return err
	}
	app.Views("tablar", viewFiles)
	app.Assets("tablar", assetFiles)
	app.Translations(texts)
	app.Commands(&scaffold.Auth{})
	app.ViewFuncs(pageassets.Funcs)
	app.ViewFuncs(config.funcs)
	app.ViewFuncs(menu.funcs)
	app.Middleware(func(m *laravel.Middleware) {
		m.Global.Append(web.MiddlewareFunc(remember))
		menu.share() // Laravel calls this after every package is registered
	})

	return nil
}
