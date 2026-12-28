// Package tablar gives a Laravel Go app the Tabler admin look.
//
// The import path ends in tablar-go, so name the package when you import it:
//
//	import tablar "github.com/takielias/tablar-go"
//
// Then list it in bootstrap/app.go:
//
//	Packages: []laravel.Package{tablar.New()},
//
// The app then serves Tabler, Bootstrap and the Tabler icons at
// /vendor/tablar/tablar.css and /vendor/tablar/tablar.js. The script sets
// window.bootstrap, so an app must not load Bootstrap a second time.
package tablar

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"

	"github.com/takielias/tablar-go/pageassets"
)

// dist is built from assets/ with npm run build. Don't edit it by hand.
//
//go:embed dist
var dist embed.FS

// Tablar is the package an app installs. Create it with [New].
type Tablar struct{}

var _ laravel.Package = (*Tablar)(nil)

// New returns the package, ready for the app's list of packages.
func New() *Tablar {
	return &Tablar{}
}

// Register adds the package to the app. Laravel calls it at startup.
func (t *Tablar) Register(app *laravel.Registrar) error {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		return err
	}
	app.Assets("tablar", files)
	app.ViewFuncs(pageassets.Funcs)

	return nil
}
