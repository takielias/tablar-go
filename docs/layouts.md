# Layouts

There are two layouts. Both use the same page view, `tablar::page`, so a page works in either.

| Layout | Navigation |
| --- | --- |
| `horizontal` | In a bar at the top. This is the default |
| `vertical` | In a sidebar, which folds into a bar on small screens |

## Choose a layout

For the whole app, in `bootstrap/app.go`:

```go
tablar.New(func(c *tablar.Config) {
	c.Layout = tablar.LayoutVertical
})
```

or in `.env`, which the code above overrides:

```ini
TABLAR_LAYOUT=vertical
```

For one page, in its handler:

```go
func Report(r *web.Request) *web.Response {
	tablar.UseLayout(r, tablar.LayoutHorizontal)

	return web.View("report", nil)
}
```

The app doesn't start with a layout that doesn't exist. The error lists the ones that do.

## Options

Set these on `tablar.Config`. Each has a default that works.

| Field | Effect |
| --- | --- |
| `Brand.Name` | The name in the navigation. The default is `APP_NAME` |
| `Brand.Logo` | The address of an image to show instead of the name |
| `Brand.DarkLogo` | Another image for dark pages. Without it, Tabler turns the logo white there |
| `Brand.URL` | Where the brand leads. The default is `/` |
| `SidebarTheme` | `tablar.ThemeLight` or `tablar.ThemeDark` keeps the sidebar that way. By default it follows the page |
| `TopHeader` | Shows a bar beside the sidebar on large screens, with the header buttons, the theme switch and the user menu. The default is `true`. Without it, the sidebar layout has no place for these on a large screen |
| `StickyTop` | Keeps the bar of the horizontal layout in view while the page scrolls |
| `BodyClass` | Extra classes for `<body>` |
| `ViteEntries` | The app's own Vite entry points, such as `resources/js/app.js`. They load after Tablar's files |

## Blocks

A page starts with `{{template "tablar::page" .}}` and defines the blocks it needs.

| Block | Holds | When a page leaves it out |
| --- | --- | --- |
| `head` | The title and other tags, usually `{{head "Users"}}` | The app's name is the title |
| `styles` | The page's own CSS | Nothing |
| `header` | The navigation | The navigation of the layout |
| `content` | The page itself | Nothing |
| `footer` | The end of the page | The footer described below |
| `scripts` | The page's own JavaScript | Nothing |

To show a page without navigation, define `header` with an empty text. Go ignores a block that is completely empty:

```html
{{define "header"}}{{""}}{{end}}
```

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

The menu links to the routes named `profile`, `settings` and `logout`, and leaves out the ones your app doesn't have. To use others, give the name of a route, a path or a URL, or an empty text to hide the item:

```go
c.Links.Profile = "account.show"
c.Links.Settings = ""
```

Signing out sends a `POST` request with a CSRF token, so make the route a `route.Post`.

## Light and dark

The switch in the header saves the choice in the browser. Until then the page follows the system. Any element with `data-bs-theme-value="light"`, `"dark"` or `"auto"` works as a switch too:

```html
<button type="button" class="btn" data-bs-theme-value="auto">Follow my system</button>
```

## Languages

The views follow the language of the request, and come in English and Bengali. To change a text, or to add a language, put the English text in a translation file of your app, such as `lang/bn.json`. Your file wins:

```json
{
    "Log Out": "বিদায়"
}
```

[lang/bn.json](../lang/bn.json) holds every text there is to translate.

## Content Security Policy

Every script that Tablar prints carries the nonce of the page, and no view has inline event handlers. Give your own scripts the nonce too:

```html
<script nonce="{{cspNonce}}">…</script>
```

## The menu

The menu is not built yet. `tablar::partials.menu` marks its place and prints nothing. Until it is ready, put your own list items in `resources/views/vendor/tablar/partials/menu.html`:

```html
<li class="nav-item"><a class="nav-link" href="/users"><span class="nav-link-title">Users</span></a></li>
```

Messages, page links and error pages are in [messages.md](messages.md).

## Replace a view

A file in `resources/views/vendor/tablar` replaces the view of the same name in this package. Replace the smallest one that does the job, because you then have to follow later changes to it yourself.

| File | Shows |
| --- | --- |
| `page.html` | The whole page |
| `partials/topbar.html` | The navigation of the horizontal layout |
| `partials/sidebar.html` | The navigation of the vertical layout |
| `partials/logo.html` | The brand |
| `partials/header.html` | The header buttons, the theme switch and the user menu |
| `partials/theme-mode.html` | The theme switch |
| `partials/user-menu.html` | The user menu |
| `partials/footer.html` | The footer |
| `partials/menu.html` | The menu |
| `alerts.html`, `pagination.html`, `error.html`, `errors/minimal.html` | See [messages.md](messages.md) |
| `partials/theme-script.html` | The script that sets the light or dark theme |
