# Customization

Options are Go code in `bootstrap/app.go`, and not a file like `config/tablar.php`:

```go
tablar.New(func(c *tablar.Config) {
	c.Brand.Name = "My shop"
	c.Layout = tablar.LayoutVertical
})
```

## Options

Set these on `tablar.Config`. Each has a default that works.

| Field | Effect |
| --- | --- |
| `Layout` | One of the [layouts](layouts.md) |
| `Menu` | The [menu](menu.md) |
| `Brand.Name` | The name in the navigation. The default is `APP_NAME` |
| `Brand.Logo` | The address of an image to show instead of the name |
| `Brand.DarkLogo` | Another image for dark pages. Without it, Tabler turns the logo white there |
| `Brand.URL` | Where the brand leads. The default is `/` |
| `SidebarTheme` | `tablar.ThemeLight` or `tablar.ThemeDark` keeps the sidebar that way. By default it follows the page. It has no effect in `vertical-transparent` |
| `TopbarTheme` | `tablar.ThemeLight` or `tablar.ThemeDark` keeps the bar at the top that way, and the bar beside a sidebar too. By default it follows the page. In `navbar-overlap` the bar is always dark |
| `SidebarHeader` | Shows a bar beside the sidebar on large screens, with the header buttons, the theme switch and the user menu. The default is `true`. Without it, the sidebar layouts have no place for these on a large screen, except `combo` |
| `StickyTop` | Keeps the bar with the brand in view while the page scrolls, in the layouts with the navigation at the top. On a phone the menu opens from that bar. `navbar-sticky` keeps the menu in view too. It has no effect in `navbar-overlap`, where the bar would cover the page |
| `HeaderButtons`, `FooterButtons`, `Version` | See [below](#header-and-footer) |
| `User`, `UserLinks` | See [below](#user-menu) |
| `BodyClass` | Extra classes for `<body>` |
| `ViteEntries` | The app's own Vite entry points, such as `resources/js/app.js`, for CSS and JavaScript on every page. They load after Tablar's files |

## Header and footer

```go
tablar.New(func(c *tablar.Config) {
	c.HeaderButtons = []tablar.Button{
		{Text: "Help", URL: "https://example.com/help", Icon: "ti ti-help"},
	}
	c.FooterButtons = c.HeaderButtons
	c.Version = "v1.2.3"
})
```

Buttons open in a new tab. The icon classes are those of [Tabler Icons](https://tabler.io/icons). The footer appears when there are buttons or a version.

## User menu

Signed-in users have a menu in the header. Tell Tablar who they are:

```go
c.User = func(ctx context.Context) tablar.UserInfo {
	user := auth.User[models.User](ctx)

	return tablar.UserInfo{Name: user.Name, Subtitle: user.Email}
}
```

Without an `AvatarURL` the menu shows the initials of the name. Without `c.User` it shows a picture of a person. The function is not called for guests.

Tablar has no pages for the profile and the settings. The menu links to the routes named `profile`, `settings` and `logout`, and leaves out the ones your app doesn't have. To use others, give the name of a route, a path or a URL, or an empty text to hide the item:

```go
c.UserLinks.Profile = "account.show"
c.UserLinks.Settings = ""
```

Signing out sends a `POST` request with a CSRF token, so make the route a `route.Post`.

## Light and dark

The switch in the header saves the choice in the browser. Until then the page follows the system. Any element with `data-bs-theme-value="light"`, `"dark"` or `"auto"` works as a switch too:

```html
<button type="button" class="btn" data-bs-theme-value="auto">Follow my system</button>
```

## Languages

The views follow the language of the request, and come in English and Bengali. To change a text, or to add a language, your app needs a file for it. This makes `lang/bn.json`, with the messages of Laravel to translate:

```shell
laravel lang:publish bn
```

The first time, import `app/lang` in `bootstrap/app.go` too, and add the files to the options:

```go
Translations: lang.Files,
```

Then add the English text and your own to the file. Your file wins over the texts of Tablar:

```json
{
    "Log Out": "বিদায়"
}
```

[lang/bn.json](../lang/bn.json) holds every text there is to translate.

![The page to sign in, in Bengali](https://docs.ebuz.xyz/tablar-go/bengali.png)

## Let the visitor choose

The theme needs no code of yours: [the switch](#light-and-dark) keeps it in the browser. Keep the layout and the language in the session. A middleware then uses them on every page.

`appearance/appearance.go`:

```go
package appearance

import (
	"slices"

	"go.laravel.com/lang"
	"go.laravel.com/web"

	tablar "github.com/takielias/tablar-go"
)

var choices = map[string][]string{
	"layout":   {"horizontal", "fluid", "vertical"},
	"language": {"en", "bn"},
}

// Apply shows the page as the visitor chose before.
func Apply(r *web.Request, next web.Next) *web.Response {
	tablar.UseLayout(r, tablar.Layout(r.Session().ValueOr("layout", "horizontal")))

	return next(r.WithContext(lang.WithLocale(r, r.Session().ValueOr("language", "en"))))
}

// Save keeps a choice and goes back to the page.
func Save(r *web.Request) *web.Response {
	name, value := r.PathValue("name"), r.PathValue("value")
	if !slices.Contains(choices[name], value) {
		return web.Abort(404)
	}
	r.Session().Put(name, value)

	return web.Back()
}
```

In `bootstrap/app.go`, import `app/appearance` and add the middleware. It must come after the session, and `Append` in the `Web` group does that:

```go
m.Web.Append(auth.Session[models.User]{}, web.MiddlewareFunc(appearance.Apply))
```

In `routes/web.go`, import `app/appearance` too, and add the route above the fallback:

```go
route.Post("/appearance/{name}/{value}", appearance.Save).Name("appearance")
```

And a button for each choice, on any page:

```html
<form method="POST" action="{{route "appearance" "name" "layout" "value" "vertical"}}">{{csrfField}}<button class="btn">Menu at the side</button></form>
<form method="POST" action="{{route "appearance" "name" "language" "value" "bn"}}">{{csrfField}}<button class="btn" lang="bn">বাংলা</button></form>
```

A page for an address without a route has no session, so it has the default layout and language. A [fallback route](messages.md#error-pages) solves that.

## Replace a view

A file in `resources/views/vendor/tablar` replaces the view of the same name in this package. Replace the smallest one that does the job, because you then have to [follow later changes](upgrading.md#copied-views) to it yourself. This copies one into your app:

```shell
laravel vendor:publish tablar partials.logo
```

| File | Shows |
| --- | --- |
| `page.html` | The whole page |
| `partials/topbar.html` | The navigation at the top |
| `partials/sidebar.html` | The navigation in a sidebar |
| `partials/logo.html` | The brand |
| `partials/header.html` | The header buttons, the theme switch and the user menu |
| `partials/theme-mode.html` | The theme switch |
| `partials/user-menu.html` | The user menu |
| `partials/footer.html` | The footer |
| `partials/menu.html` | The first level of the menu |
| `partials/menu-item.html` | The levels below it |
| `partials/menu-icon.html`, `partials/menu-label.html` | The icon and the label of an item |
| `auth/*.html`, `partials/input.html` | See [Sign-in Pages](login.md#change-a-page) |
| `partials/head.html` | What is in `<head>` on every page |
| `alerts.html`, `pagination.html`, `error-message.html`, `errors/minimal.html` | See [Alerts, Page Links & Errors](messages.md) |
| `partials/theme-script.html` | The script that sets the light or dark theme |

There is no option like `views_path`: your views are always in that folder.
