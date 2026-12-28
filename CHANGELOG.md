# Changelog

Versions follow [semantic versioning](https://semver.org). Before v1.0.0 a minor version may break something; a patch version may not.

## Unreleased

- The `tablar` package, which an app can list in `bootstrap/app.go`.
- The page layout `tablar::page`, horizontal or with a sidebar, for the whole app or for one page with `tablar.UseLayout`.
- The header with buttons, a light and dark switch and a user menu, and the footer.
- The menu, with any number of levels, permissions, labels and an active item. `tablar.MenuFor` changes it from code, at startup or per request, and `tablar.CheckMenu` finds bad routes in a test.
- `tablar::alerts`, `tablar::pagination`, `tablar::error` and `tablar::errors.minimal`.
- Bengali texts.
- `pageassets`, the template functions that let a component ask for its own CSS and JS.
- `tablar.css` and `tablar.js`: Tabler 1.4.0 with Bootstrap 5.3.7, and Tabler Icons 3.63.0. An app needs no Node.
- A click or Tab out of an open dropdown keeps the focus where the visitor put it. Bootstrap would move it back.
- `THIRD_PARTY_NOTICES.md` with the licences of these libraries.
