package tablar

import (
	"context"
	"html/template"

	"go.laravel.com/view"
)

// funcs returns the template functions that the package's views call.
func (c Config) funcs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"tablarConfig": func() Config { return c },
		"tablarLayout": func() (layoutSpec, error) { return c.layoutOf(ctx) },
		"tablarVite": func() (template.HTML, error) {
			if len(c.ViteEntries) == 0 {
				return "", nil
			}

			return view.Funcs(ctx)["vite"].(func(...string) (template.HTML, error))(c.ViteEntries...)
		},
	}
}
