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

	total, page int // of a paginator with ten items on a page
}

const simplePage = `{{template "tablar::page" .}}{{define "content"}}<p>Hello</p>{{end}}`

const (
	alerts    = `{{template "tablar::alerts" .}}`
	paginator = `{{template "tablar::pagination" .Paginator}}`
)

var pages = map[string]goPage{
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
	"error-in-layout":         {notFound: true, view: `{{template "tablar::page" .}}{{define "content"}}{{template "tablar::error" .}}{{end}}`},
	"error-alone":             {notFound: true, view: `{{template "tablar::errors.minimal" .}}`},
	"page-vertical-header":    {view: simplePage, configure: sidebar("", true), user: true},
}

func sidebar(theme tablar.Theme, topHeader bool) func(c *tablar.Config) {
	return func(c *tablar.Config) {
		c.Layout, c.SidebarTheme, c.TopHeader = tablar.LayoutVertical, theme, topHeader
	}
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
	c.Links = tablar.Links{Profile: "/profile", Settings: "/settings", Logout: "/logout"}
	c.User = func(ctx context.Context) tablar.UserInfo {
		return tablar.UserInfo{Name: auth.User[testapp.User](ctx).Name, Subtitle: "Software Engineer"}
	}
}
