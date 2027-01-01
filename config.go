package tablar

import (
	"context"
	"errors"
	"fmt"
	"slices"

	laravel "go.laravel.com"
)

// Config holds the choices an app makes in [New]. Every field has a default
// that works, so an app sets only what it wants to change.
type Config struct {
	// Layout is the layout of every page that doesn't choose one itself or with
	// [UseLayout]. The default is TABLAR_LAYOUT from the environment, or else
	// LayoutHorizontal.
	Layout Layout

	// Menu holds the items of the navigation.
	Menu []Item

	// Brand is shown at the start of the navigation.
	Brand Brand

	// SidebarTheme keeps the sidebar light or dark. By default it follows the
	// rest of the page.
	SidebarTheme Theme

	// TopbarTheme keeps the bar at the top light or dark, also the one beside a
	// sidebar. By default it follows the rest of the page. In LayoutNavbarOverlap
	// the bar is always dark.
	TopbarTheme Theme

	// SidebarHeader shows a bar above the page beside the sidebar on large screens.
	// It holds the header buttons, the theme switch and the user menu, which
	// have no other place there. The default is true.
	SidebarHeader bool

	// HeaderButtons are shown in the header, except on phones.
	HeaderButtons []Button

	// FooterButtons are shown as links in the footer.
	FooterButtons []Button

	// Version is the version of the app, shown in the footer.
	Version string

	// User describes the signed-in user for the user menu. It is not called for
	// guests. Without it, the menu shows a picture of a person and no name.
	//
	//	c.User = func(ctx context.Context) tablar.UserInfo {
	//		user := auth.User[models.User](ctx)
	//
	//		return tablar.UserInfo{Name: user.Name, Subtitle: user.Email}
	//	}
	User func(ctx context.Context) UserInfo

	// UserLinks are the addresses in the user menu.
	UserLinks UserLinks

	// StickyTop keeps the top bar in view while the page scrolls, except in
	// LayoutNavbarOverlap.
	StickyTop bool

	// BodyClass holds extra classes for the body element.
	BodyClass string

	// ViteEntries lists the app's own Vite entry points, such as
	// "resources/js/app.js". They load after Tablar's files.
	ViteEntries []string
}

// Brand is the name or logo that leads to the home page.
type Brand struct {
	// Name is shown when there is no logo, and describes the logo to people who
	// can't see it. The default is the app's name.
	Name string

	// Logo is the address of an image, such as "/images/logo.svg".
	Logo string

	// DarkLogo replaces Logo on dark pages. Without it, Tabler turns the logo
	// white there.
	DarkLogo string

	// URL is where the brand leads. The default is "/".
	URL string
}

// Button is a link in the header or the footer. It opens in a new tab.
type Button struct {
	Text string
	URL  string

	// Icon holds the classes of a Tabler icon, such as "ti ti-brand-github".
	Icon string
}

// UserInfo is what the user menu shows about the signed-in user.
type UserInfo struct {
	Name string

	// Subtitle is a line under the name, such as an email address or a role.
	Subtitle string

	// AvatarURL is the address of a picture. Without it, the menu shows the
	// initials of the name.
	AvatarURL string
}

// UserLinks are addresses in the user menu. Each is the name of a route, a path such
// as "/account" or a full URL. An empty one hides its item.
//
// By default these are the routes "profile", "settings" and "logout", and an
// item is hidden as long as the app has no such route.
type UserLinks struct {
	Profile  string
	Settings string

	// Logout receives a POST request with a CSRF token.
	Logout string
}

var defaultUserLinks = UserLinks{Profile: "profile", Settings: "settings", Logout: "logout"}

// Theme is a color scheme. The empty Theme follows the page.
type Theme string

const (
	ThemeLight Theme = "light"
	ThemeDark  Theme = "dark"
)

func (t Theme) check(field string) error {
	if !slices.Contains([]Theme{"", ThemeLight, ThemeDark}, t) {
		return fmt.Errorf("%s is %q, want %q, %q or nothing", field, t, ThemeLight, ThemeDark)
	}

	return nil
}

// defaults returns the configuration before the app changes it.
func defaults(app *laravel.Registrar) Config {
	return Config{
		Layout:        Layout(app.Env().String("TABLAR_LAYOUT", string(LayoutHorizontal))),
		Brand:         Brand{Name: app.Config().App.Name, URL: "/"},
		SidebarHeader: true,
		UserLinks:     defaultUserLinks,
	}
}

func (c Config) check() error {
	if _, err := c.Layout.spec(); err != nil {
		return err
	}

	return errors.Join(c.SidebarTheme.check("SidebarTheme"), c.TopbarTheme.check("TopbarTheme"))
}
