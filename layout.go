package tablar

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.laravel.com/web"
)

// Layout is the arrangement of navigation and content on a page.
type Layout string

const (
	// LayoutHorizontal has the navigation in a bar at the top.
	LayoutHorizontal Layout = "horizontal"

	// LayoutVertical has the navigation in a sidebar.
	LayoutVertical Layout = "vertical"
)

// layoutSpec is what sets one layout apart from another. The page shell,
// views/page.html, reads it.
type layoutSpec struct {
	Name     Layout
	Sidebar  bool
	NavClass string
}

var layouts = map[Layout]layoutSpec{
	LayoutHorizontal: {NavClass: "navbar navbar-expand-md d-print-none"},
	LayoutVertical:   {NavClass: "navbar navbar-vertical navbar-expand-lg", Sidebar: true},
}

func (l Layout) spec() (layoutSpec, error) {
	spec, ok := layouts[l]
	if !ok {
		var names []string
		for _, name := range slices.Sorted(maps.Keys(layouts)) {
			names = append(names, string(name))
		}

		return layoutSpec{}, fmt.Errorf("there's no layout named %q, choose one of: %s", l, strings.Join(names, ", "))
	}
	spec.Name = l

	return spec, nil
}

type pageKey struct{}

// page is what Tablar remembers about one request.
type page struct {
	request *web.Request
	layout  Layout
}

// remember gives each request a page. It runs for every request, also for one
// that ends on an error page because its URL has no route.
func remember(r *web.Request, next web.Next) *web.Response {
	p := &page{}
	p.request = r.WithContext(context.WithValue(r.Context(), pageKey{}, p))

	return next(p.request)
}

// UseLayout shows the page of this request in another layout than the app's:
//
//	func Report(r *web.Request) *web.Response {
//		tablar.UseLayout(r, tablar.LayoutHorizontal)
//
//		return web.View("report", nil)
//	}
func UseLayout(r *web.Request, layout Layout) {
	if p, ok := r.Value(pageKey{}).(*page); ok {
		p.layout = layout
	}
}

// layoutOf returns the layout for the request that ctx belongs to.
func (c Config) layoutOf(ctx context.Context) (layoutSpec, error) {
	if p, ok := ctx.Value(pageKey{}).(*page); ok && p.layout != "" {
		return p.layout.spec()
	}

	return c.Layout.spec()
}
