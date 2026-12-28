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
	session   map[string]any
}

const simplePage = `{{template "tablar::page" .}}{{define "content"}}<p>Hello</p>{{end}}`

var pages = map[string]goPage{
	"footer":                 {view: `{{template "tablar::partials.footer" .}}`},
	"page-horizontal-guest":  {view: simplePage},
	"page-horizontal-user":   {view: simplePage, user: true},
	"page-horizontal-sticky": {view: simplePage, configure: func(c *tablar.Config) { c.StickyTop, c.HeaderButtons = true, nil }},
	"page-vertical-guest":    {view: simplePage, configure: sidebar("", false)},
	"page-vertical-user":     {view: simplePage, configure: sidebar("", false), user: true},
	"page-vertical-light":    {view: simplePage, configure: sidebar(tablar.ThemeLight, false)},
	"page-vertical-dark":     {view: simplePage, configure: sidebar(tablar.ThemeDark, false)},
	"page-vertical-header":   {view: simplePage, configure: sidebar("", true), user: true},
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
