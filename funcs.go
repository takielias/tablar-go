package tablar

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"strings"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/urls"
	"go.laravel.com/view"
)

// funcs returns the template functions that the package's views call.
func (c Config) funcs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"tablarConfig":    func() Config { return c },
		"tablarLayout":    func() (layoutSpec, error) { return c.layoutOf(ctx) },
		"tablarUseLayout": func(block template.HTML) (string, error) { return useLayoutOfView(ctx, block) },
		"tablarBodyClass": func() (string, error) {
			layout, err := c.layoutOf(ctx)

			return strings.TrimSpace(layout.BodyClass + " " + c.BodyClass), err
		},
		"tablarTopbarTheme": func() (string, error) {
			layout, err := c.layoutOf(ctx)
			if layout.Overlap {
				return string(ThemeDark), err
			}

			return string(c.TopbarTheme), err
		},
		"tablarUser":      func() UserInfo { return c.user(ctx) },
		"tablarUserLinks": func() (UserLinks, error) { return c.UserLinks.resolve(ctx) },
		"tablarAlerts":    newAlerts,
		"tablarInput":     newInput,
		"tablarHasRoute":  func(name string) bool { return urls.Has(ctx, name) },
		"tablarPages":     newPages,
		"tablarVite": func() (template.HTML, error) {
			if len(c.ViteEntries) == 0 {
				return "", nil
			}

			return view.Funcs(ctx)["vite"].(func(...string) (template.HTML, error))(c.ViteEntries...)
		},
	}
}

func (c Config) user(ctx context.Context) UserInfo {
	if c.User == nil || !auth.Check(ctx) {
		return UserInfo{}
	}

	return c.User(ctx)
}

// Initials returns the first letters of the first and the last name.
func (u UserInfo) Initials() string {
	names := strings.Fields(u.Name)
	if len(names) > 2 {
		names = []string{names[0], names[len(names)-1]}
	}
	var initials []rune
	for _, name := range names {
		initials = append(initials, unicode.ToUpper([]rune(name)[0]))
	}

	return string(initials)
}

// resolve turns the names of routes into URLs.
func (l UserLinks) resolve(ctx context.Context) (UserLinks, error) {
	var err error
	resolve := func(field, link, byDefault string) string {
		switch {
		case link == "":
			return ""
		case strings.ContainsAny(link, "/:"):
			return urls.To(ctx, link)
		case link == byDefault && !urls.Has(ctx, link):
			return ""
		}
		url, wrong := urls.Route(ctx, link)
		if wrong != nil {
			err = errors.Join(err, fmt.Errorf("tablar: UserLinks.%s is neither a route nor a path like \"/account\": %w", field, wrong))
		}

		return url
	}

	return UserLinks{
		Profile:  resolve("Profile", l.Profile, defaultUserLinks.Profile),
		Settings: resolve("Settings", l.Settings, defaultUserLinks.Settings),
		Logout:   resolve("Logout", l.Logout, defaultUserLinks.Logout),
	}, err
}
