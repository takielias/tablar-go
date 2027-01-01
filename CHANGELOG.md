# Changelog

Versions follow [semantic versioning](https://semver.org). Before v1.0.0 a minor version may break something; a patch version may not.

## v0.1.0 - 2027-01-01

The first version.

- The `tablar` package, which an app can list in `bootstrap/app.go`.
- The page `tablar::page` in eleven layouts: `horizontal`, `boxed`, `fluid`, `navbar-sticky`, `condensed`, `navbar-overlap`, `vertical`, `fluid-vertical`, `vertical-right`, `vertical-transparent` and `combo`. An app chooses one for all pages, a handler for one page with `tablar.UseLayout`, and a view with the block `layout`.
- `TopbarTheme` and `SidebarTheme`, which keep a bar light or dark whatever the page is.
- `StickyTop`, which keeps the bar at the top in view. On a phone the menu opens from it, wherever the page is.
- The header with buttons, a light and dark switch and a user menu, and the footer.
- The menu, with any number of levels, permissions, labels and an active item. `tablar.MenuFor` changes it from code, at startup or per request, and `tablar.CheckMenu` finds bad routes in a test.
- In a bar at the top, a long menu goes on to the next line. At the edge of the screen its items open to the left.
- `tablar::alerts`, `tablar::pagination`, `tablar::error-message` and `tablar::errors.minimal`.
- For the keyboard and screen readers: a link that skips the menu, real buttons, names for what has no text, and a focus that doesn't get lost.
- Text with a contrast of at least 4.5 in both themes. Some colors of Tabler are changed for this. Its other colors, such as white text on a green button, are not.
- The sign-in page `tablar::auth.login`, with "remember me" and a button that shows the password.
- `tablar::auth.register`, `tablar::auth.forgot-password`, `tablar::auth.reset-password` and `tablar::auth.verify-email`.
- The command `laravel tablar:auth`, which writes the handlers and routes of these pages into an app.
- `tablar::auth.page`, the same look without navigation for your own pages.
- Bengali texts.
- `pageassets`, the template functions that let a component ask for its own CSS and JS.
- `tablar.css` and `tablar.js`: Tabler 1.4.0 with Bootstrap 5.3.7, and Tabler Icons 3.63.0. An app needs no Node.
- A click or Tab out of an open dropdown keeps the focus where the visitor put it. Bootstrap would move it back.
- `THIRD_PARTY_NOTICES.md` with the licences of these libraries.
- Guides in `docs/`, from a new app to the step from Tablar for PHP, and an example app.
