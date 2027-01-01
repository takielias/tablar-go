package parity

import (
	"context"

	"go.laravel.com/auth"

	tablar "github.com/takielias/tablar-go"
	"github.com/takielias/tablar-go/internal/testapp"
)

// goPage is the Go side of a case.
type goPage struct {
	view      string
	configure func(c *tablar.Config)
	user      bool
	notFound  bool // the view is that of a 404 error
	locale    string
	session   map[string]any
	errors    []string // of a form

	routes  []string          // names, each at a path of the same name
	invalid map[string]string // errors of a form by field
	data    map[string]any

	total, page int // of a paginator with ten items on a page

	menu bool // the case has visits by a guest, a member and an admin
}

const simplePage = `{{template "tablar::page" .}}{{define "content"}}<p>Hello</p>{{end}}`

const (
	alerts    = `{{template "tablar::alerts" .}}`
	menuView  = `<ul>{{template "tablar::partials.menu" .}}</ul>`
	paginator = `{{template "tablar::pagination" .Paginator}}`
)

var pages = map[string]goPage{
	"menu-horizontal":         {view: menuView, menu: true, configure: menu(tablar.LayoutHorizontal)},
	"menu-vertical":           {view: menuView, menu: true, configure: menu(tablar.LayoutVertical)},
	"footer":                  {view: `{{template "tablar::partials.footer" .}}`},
	"page-horizontal-guest":   {view: simplePage},
	"page-horizontal-user":    {view: simplePage, user: true},
	"page-horizontal-bengali": {view: simplePage, user: true, locale: "bn"},
	"page-horizontal-sticky":  {view: simplePage, configure: func(c *tablar.Config) { c.StickyTop, c.HeaderButtons = true, nil }},
	"page-vertical-guest":     {view: simplePage, configure: sidebar("", false)},
	"page-vertical-user":      {view: simplePage, configure: sidebar("", false), user: true},
	"page-vertical-light":     {view: simplePage, configure: sidebar(tablar.ThemeLight, false)},
	"page-vertical-dark":      {view: simplePage, configure: sidebar(tablar.ThemeDark, false)},
	"alert-none":              {view: alerts},
	"alert-message":           {view: alerts, session: map[string]any{"message": "For your information"}},
	"alert-success":           {view: alerts, session: map[string]any{"success": "It is saved"}},
	"alert-warning":           {view: alerts, session: map[string]any{"warning": "The disk is nearly full"}},
	"alert-error":             {view: alerts, session: map[string]any{"error": "It failed"}},
	"alert-two":               {view: alerts, session: map[string]any{"success": "It is saved", "error": "But the email failed"}},
	"alert-form":              {view: alerts, errors: []string{"The name is required.", "The name is too short.", "The email is <wrong>."}},
	"pagination-single":       {view: paginator, total: 10, page: 1},
	"pagination-first":        {view: paginator, total: 95, page: 1},
	"pagination-few":          {view: paginator, total: 25, page: 2},
	"pagination-middle":       {view: paginator, total: 200, page: 10},
	"pagination-last":         {view: paginator, total: 95, page: 10},
	"error-in-layout":         {notFound: true, view: `{{template "tablar::page" .}}{{define "content"}}{{template "tablar::error-message" .}}{{end}}`},
	"error-alone":             {notFound: true, view: `{{template "tablar::errors.minimal" .}}`},
	"page-vertical-header":    {view: simplePage, configure: sidebar("", true), user: true},

	"layout-boxed":         {view: simplePage, configure: layout(tablar.LayoutBoxed), user: true},
	"layout-fluid":         {view: simplePage + `{{define "layout"}}fluid{{end}}`, user: true},
	"layout-navbar-sticky": {view: simplePage, configure: layout(tablar.LayoutNavbarSticky), user: true},

	"layout-condensed":      {view: simplePage, configure: condensed(tablar.ThemeLight), user: true},
	"layout-condensed-dark": {view: simplePage, configure: condensed(tablar.ThemeDark), user: true},
	"layout-navbar-overlap": {view: simplePage, configure: layout(tablar.LayoutNavbarOverlap), user: true},

	"layout-fluid-vertical":       {view: simplePage, configure: layout(tablar.LayoutFluidVertical), user: true},
	"layout-vertical-right":       {view: simplePage, configure: layout(tablar.LayoutVerticalRight), user: true},
	"layout-vertical-transparent": {view: simplePage, configure: layout(tablar.LayoutVerticalTransparent), user: true},
	"layout-combo":                {view: simplePage, configure: layout(tablar.LayoutCombo), user: true},

	"auth-login":        signIn("login", goPage{}),
	"auth-login-errors": signIn("login", goPage{invalid: map[string]string{"email": "The email field is required.", "password": "The password field is required."}}),

	"auth-register": signIn("register", goPage{}),
	"auth-register-errors": signIn("register", goPage{invalid: map[string]string{
		"name": "The name field is required.", "email": "The email field is required.", "password": "The password field is required.",
	}}),
	"auth-verify":               signIn("verify-email", goPage{user: true, data: map[string]any{"Email": "ada@example.com"}}),
	"auth-verify-sent":          signIn("verify-email", goPage{user: true, data: map[string]any{"Email": "ada@example.com"}, session: map[string]any{"success": "We sent a new link to your email address."}}),
	"auth-forgot-password":      signIn("forgot-password", goPage{}),
	"auth-forgot-password-sent": signIn("forgot-password", goPage{session: map[string]any{"success": "We sent a link."}}),
	"auth-reset-password":       signIn("reset-password", goPage{data: resetLink}),
	"auth-reset-password-errors": signIn("reset-password", goPage{data: resetLink, invalid: map[string]string{
		"email": "This link is old.", "password": "The password field is required.",
	}}),
}

var resetLink = map[string]any{"Token": "abc", "Email": "ada@example.com"}

// signIn is a sign-in page, in an app that has all of them.
func signIn(view string, page goPage) goPage {
	page.view = `{{template "tablar::auth.` + view + `" .}}`
	page.routes = []string{"login", "register", "password.request", "password.email", "password.update", "verification.send"}

	return page
}

func menu(layout tablar.Layout) func(c *tablar.Config) {
	return func(c *tablar.Config) { c.Layout, c.Menu = layout, menuItems }
}

// menuItems is the menu of cases/menu-*.json.
var menuItems = []tablar.Item{
	{Text: "Home", Route: "home", Icon: "ti ti-home"},
	{
		Text: "Users", Route: "users.show", Params: []any{7}, Icon: "ti ti-users", IconColor: "red", Active: []string{"users*"},
		ID: "users", Class: "mt-2", Attrs: map[string]any{"data-help": "users"},
	},
	{Text: "Tabler", URL: "https://tabler.io", Target: "_blank"},
	{Text: "Reports", Icon: "ti ti-chart-bar", ID: "reports", Class: "mb-2", Children: []tablar.Item{
		{Text: "Sales", Icon: "ti ti-coin", Label: "New", LabelColor: "green", Children: []tablar.Item{
			{Text: "This month", URL: "reports/sales/month", Icon: "ti ti-calendar"},
			{Text: "By country", URL: "reports/sales/country", Class: "fw-bold"},
			{Text: "Margins", URL: "reports/sales/margins", Can: []tablar.Ability{admins}},
		}},
		{Text: "Visitors", URL: "reports/visitors", Can: []tablar.Ability{members}},
	}},
	{Text: "Account", Can: []tablar.Ability{members}, Children: []tablar.Item{{Text: "Invoices", URL: "account/invoices"}}},
	{Text: "Admin", Icon: "ti ti-lock", Can: []tablar.Ability{admins, nobody}, Children: []tablar.Item{
		{Text: "Team", URL: "admin/team", Can: []tablar.Ability{admins}},
		{Text: "Settings", Children: []tablar.Item{{Text: "Billing", URL: "admin/billing", Can: []tablar.Ability{admins}}}},
	}},
	{Text: "Tools", Children: []tablar.Item{{Text: "Backups", URL: "tools/backups", Can: []tablar.Ability{admins}}}},
}

var (
	members = auth.Ability[testapp.User](func(context.Context, *testapp.User) error { return nil })
	admins  = auth.Ability[testapp.User](func(_ context.Context, user *testapp.User) error { return auth.Allow(user.Admin) })
	nobody  = auth.Ability[testapp.User](func(context.Context, *testapp.User) error { return auth.Allow(false) })
)

func sidebar(theme tablar.Theme, sidebarHeader bool) func(c *tablar.Config) {
	return func(c *tablar.Config) {
		c.Layout, c.SidebarTheme, c.SidebarHeader = tablar.LayoutVertical, theme, sidebarHeader
	}
}

// layout has no bar beside the sidebar unless the layout itself has one, as in PHP.
func layout(layout tablar.Layout) func(c *tablar.Config) {
	return func(c *tablar.Config) { c.Layout, c.SidebarHeader = layout, false }
}

func condensed(theme tablar.Theme) func(c *tablar.Config) {
	return func(c *tablar.Config) { c.Layout, c.TopbarTheme = tablar.LayoutCondensed, theme }
}

// likePHP sets what the configuration of the PHP cases sets.
func likePHP(c *tablar.Config) {
	c.Brand.Logo = "/assets/logo.svg"
	c.Version = "v1.2.3"
	c.HeaderButtons = []tablar.Button{
		{Text: "Source code", URL: "https://example.com/source", Icon: "ti ti-brand-github"},
		{Text: "Help & support", URL: "https://example.com/help"},
	}
	c.FooterButtons = c.HeaderButtons
	c.UserLinks = tablar.UserLinks{Profile: "/profile", Settings: "/settings", Logout: "/logout"}
	c.User = func(ctx context.Context) tablar.UserInfo {
		return tablar.UserInfo{Name: auth.User[testapp.User](ctx).Name, Subtitle: "Software Engineer"}
	}
}
