package tablar

import (
	"fmt"
	"slices"

	laravel "go.laravel.com"
)

// Config holds the choices an app makes in [New]. Every field has a default
// that works, so an app sets only what it wants to change.
type Config struct {
	// Layout is the layout of every page that doesn't choose one with
	// [UseLayout]. The default is TABLAR_LAYOUT from the environment, or else
	// LayoutHorizontal.
	Layout Layout

	// Brand is shown at the start of the navigation.
	Brand Brand

	// SidebarTheme keeps the sidebar light or dark. By default it follows the
	// rest of the page.
	SidebarTheme Theme

	// StickyTop keeps the top bar in view while the page scrolls.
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

// Theme is a color scheme. The empty Theme follows the page.
type Theme string

const (
	ThemeLight Theme = "light"
	ThemeDark  Theme = "dark"
)

// defaults returns the configuration before the app changes it.
func defaults(app *laravel.Registrar) Config {
	return Config{
		Layout: Layout(app.Env().String("TABLAR_LAYOUT", string(LayoutHorizontal))),
		Brand:  Brand{Name: app.Config().App.Name, URL: "/"},
	}
}

func (c Config) check() error {
	if _, err := c.Layout.spec(); err != nil {
		return err
	}
	if !slices.Contains([]Theme{"", ThemeLight, ThemeDark}, c.SidebarTheme) {
		return fmt.Errorf("SidebarTheme is %q, want %q, %q or nothing", c.SidebarTheme, ThemeLight, ThemeDark)
	}

	return nil
}
