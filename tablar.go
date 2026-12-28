// Package tablar gives a Laravel Go app the Tabler admin look.
//
// The import path ends in tablar-go, so name the package when you import it:
//
//	import tablar "github.com/takielias/tablar-go"
//
// Then list it in bootstrap/app.go:
//
//	Packages: []laravel.Package{tablar.New()},
package tablar

import (
	laravel "go.laravel.com"

	"github.com/takielias/tablar-go/pageassets"
)

// Tablar is the package an app installs. Create it with [New].
type Tablar struct{}

var _ laravel.Package = (*Tablar)(nil)

// New returns the package, ready for the app's list of packages.
func New() *Tablar {
	return &Tablar{}
}

// Register adds the package to the app. Laravel calls it at startup.
func (t *Tablar) Register(app *laravel.Registrar) error {
	app.ViewFuncs(pageassets.Funcs)

	return nil
}
