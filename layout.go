package tablar

import (
	"context"
	"fmt"
	"html/template"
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

	// LayoutBoxed is LayoutHorizontal in a box in the middle of a large screen.
	LayoutBoxed Layout = "boxed"

	// LayoutFluid is LayoutHorizontal over the whole width of the screen.
	LayoutFluid Layout = "fluid"

	// LayoutNavbarSticky is LayoutHorizontal with the navigation always in view.
	LayoutNavbarSticky Layout = "navbar-sticky"

	// LayoutCondensed has the brand, the menu and the user in one bar at the top.
	LayoutCondensed Layout = "condensed"

	// LayoutNavbarOverlap is LayoutCondensed with a dark bar that reaches behind
	// the start of the page.
	LayoutNavbarOverlap Layout = "navbar-overlap"

	// LayoutVertical has the navigation in a sidebar.
	LayoutVertical Layout = "vertical"

	// LayoutFluidVertical is LayoutVertical over the whole width of the screen.
	LayoutFluidVertical Layout = "fluid-vertical"

	// LayoutVerticalRight is LayoutVertical with the sidebar on the right.
	LayoutVerticalRight Layout = "vertical-right"

	// LayoutVerticalTransparent is LayoutVertical with a sidebar that has the
	// background of the page.
	LayoutVerticalTransparent Layout = "vertical-transparent"

	// LayoutCombo has a sidebar and always a bar above the page, whatever
	// SidebarHeader says.
	LayoutCombo Layout = "combo"
)

// layoutSpec is what sets one layout apart from another. The views page.html,
// topbar.html and sidebar.html read it.
type layoutSpec struct {
	Name      Layout
	NavClass  string
	BodyClass string

	// Sticky keeps the whole navigation in view.
	Sticky bool

	// OneBar has the menu in the same bar as the brand.
	OneBar bool

	// Overlap shows the page on top of the bar. The bar is then always dark, and
	// can't stay in view, because it would cover the page.
	Overlap bool

	Sidebar bool

	// Header is the bar beside the sidebar, also without SidebarHeader.
	Header bool

	// Transparent shows the page behind the sidebar, which then can't have a
	// theme of its own.
	Transparent bool
}

const (
	topClass  = "navbar navbar-expand-md d-print-none"
	oneClass  = "navbar navbar-expand-xl d-print-none"
	sideClass = "navbar navbar-vertical navbar-expand-lg"
)

var layouts = map[Layout]layoutSpec{
	LayoutHorizontal:          {NavClass: topClass},
	LayoutBoxed:               {NavClass: topClass, BodyClass: "layout-boxed"},
	LayoutFluid:               {NavClass: topClass, BodyClass: "layout-fluid"},
	LayoutNavbarSticky:        {NavClass: topClass, Sticky: true},
	LayoutCondensed:           {NavClass: oneClass, OneBar: true},
	LayoutNavbarOverlap:       {NavClass: oneClass + " navbar-overlap", OneBar: true, Overlap: true},
	LayoutVertical:            {NavClass: sideClass, Sidebar: true},
	LayoutFluidVertical:       {NavClass: sideClass, Sidebar: true, BodyClass: "layout-fluid"},
	LayoutVerticalRight:       {NavClass: sideClass + " navbar-right", Sidebar: true},
	LayoutVerticalTransparent: {NavClass: sideClass + " navbar-transparent", Sidebar: true, Transparent: true},
	LayoutCombo:               {NavClass: sideClass, Sidebar: true, Header: true},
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

// UseLayout shows the page of this request in another layout than the app's. A
// view that defines the block "layout" chooses for itself and wins.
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

// useLayoutOfView shows the page in the layout that the view named in its block
// "layout". Most views leave it empty.
func useLayoutOfView(ctx context.Context, block template.HTML) (string, error) {
	name := Layout(strings.TrimSpace(string(block)))
	if name == "" {
		return "", nil
	}
	if _, err := name.spec(); err != nil {
		return "", err
	}
	if p, ok := ctx.Value(pageKey{}).(*page); ok {
		p.layout = name
	}

	return "", nil
}

// layoutOf returns the layout for the request that ctx belongs to.
func (c Config) layoutOf(ctx context.Context) (layoutSpec, error) {
	if p, ok := ctx.Value(pageKey{}).(*page); ok && p.layout != "" {
		return p.layout.spec()
	}

	return c.Layout.spec()
}
