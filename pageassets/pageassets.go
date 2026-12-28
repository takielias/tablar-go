// Package pageassets lets a component ask for its own CSS and JS while a page
// renders, so that each file is loaded once, and only on pages that need it.
//
// It is meant for authors of component packages. Such a package registers
// [Funcs] and calls tablarUse in its views:
//
//	app.ViewFuncs(pageassets.Funcs)
//
//	{{tablarUse "kit/kit.css" "kit/kit.js"}}
//
// The page layout renders its content first, then prints the links:
//
//	{{- $content := render "content" . -}}
//	{{range tablarStyles}}<link rel="stylesheet" href="{{.}}">{{end}}
//	{{range tablarScripts}}<script type="module" src="{{.}}" nonce="{{tablarNonce}}"></script>{{end}}
//
// # Compatibility
//
// Laravel keeps one function for each name, from the package registered last.
// So every package must import this one and must not copy it. Go then builds an
// app with a single version, whatever versions the packages were released
// with. A copy in another package would replace some of the functions but not
// others, and files would go missing without an error.
//
// Released packages call these functions from their views, where the compiler
// can't check them. Functions may be added, but not removed, renamed or given
// another meaning.
package pageassets

import (
	"context"
	"fmt"
	"html/template"
	"path"
	"slices"
	"strings"

	"go.laravel.com/view"
	"go.laravel.com/vite"
)

// Funcs returns the template functions for one render:
//
//   - tablarUse asks for files, each written as "namespace/file.css" or
//     "namespace/file.js". It prints nothing.
//   - tablarStyles lists the URLs of the CSS files asked for so far.
//   - tablarScripts lists the URLs of the JS files asked for so far.
//   - tablarNonce returns the page's Content-Security-Policy nonce, or "".
//
// Pass it to [laravel.Registrar.ViewFuncs]. Laravel calls it once for each
// render, so the list of files belongs to that render alone.
func Funcs(ctx context.Context) template.FuncMap {
	var styles, scripts []string

	use := func(names ...string) (string, error) {
		for _, name := range names {
			namespace, file, ok := strings.Cut(name, "/")
			if !ok || namespace == "" {
				return "", fmt.Errorf("tablarUse: %q has no namespace, as in \"kit/kit.css\"", name)
			}
			list := &styles
			switch path.Ext(file) {
			case ".css":
			case ".js":
				list = &scripts
			default:
				return "", fmt.Errorf("tablarUse: %q is not a .css or .js file", name)
			}
			if url := view.VendorAsset(ctx, namespace, file); !slices.Contains(*list, url) {
				*list = append(*list, url)
			}
		}

		return "", nil
	}

	return template.FuncMap{
		"tablarUse":     use,
		"tablarStyles":  func() []string { return styles },
		"tablarScripts": func() []string { return scripts },
		"tablarNonce":   func() string { return vite.CSPNonce(ctx) },
	}
}
