# tablar-go

[Tabler](https://tabler.io) admin layouts for [Laravel Go](https://laravel.com/go): a Go version of [takielias/tablar](https://github.com/takielias/tablar).

It has eleven layouts, a menu you write in Go, and pages to sign in, register, reset a password and verify an email address. Pages that read from right to left come in v0.2.0.

This is an early version, and Laravel Go itself is still in beta. Until v1.0.0 a minor version may break something, so read the [changelog](CHANGELOG.md) before you update.

## Use

You need Go 1.27 or later. In your Laravel Go app:

```shell
go get github.com/takielias/tablar-go
```

[Installation](https://docs.ebuz.xyz/tablar-go/installation) and the [Quick Start](https://docs.ebuz.xyz/tablar-go/quick-start) go from a new app to a page with a menu and a form. In short, the import path ends in `tablar-go` and the package is called `tablar`, so name it in the import:

```go
import (
	laravel "go.laravel.com"

	tablar "github.com/takielias/tablar-go"
)

// bootstrap/app.go
Packages: []laravel.Package{tablar.New()},
```

A page then fills the blocks of the layout:

```html
{{template "tablar::page" .}}

{{define "head"}}{{head "Users"}}{{end}}

{{define "content"}}
<div class="page-body"><div class="container-xl">…</div></div>
{{end}}
```

Tabler, Bootstrap and the Tabler icons come with the package. Your app needs no Node and must not load Bootstrap again.

The guides are at **[docs.ebuz.xyz/tablar-go](https://docs.ebuz.xyz/tablar-go/)**:

- [Installation](https://docs.ebuz.xyz/tablar-go/installation), [Quick Start](https://docs.ebuz.xyz/tablar-go/quick-start) and [Sign-in Pages](https://docs.ebuz.xyz/tablar-go/login)
- [Usage](https://docs.ebuz.xyz/tablar-go/usage): the blocks of a page
- [Layouts](https://docs.ebuz.xyz/tablar-go/layouts), with a picture of each, and [Icons](https://docs.ebuz.xyz/tablar-go/icons)
- [Customization](https://docs.ebuz.xyz/tablar-go/customization): all options, languages, and views of your own
- [Menu](https://docs.ebuz.xyz/tablar-go/menu) and [Permission](https://docs.ebuz.xyz/tablar-go/permission)
- [Forms and dialogs](https://docs.ebuz.xyz/tablar-go/forms)
- [Alerts, page links and error pages](https://docs.ebuz.xyz/tablar-go/messages)
- [Running in production](https://docs.ebuz.xyz/tablar-go/running): files, an app below a path, and a Content Security Policy
- [Coming from Tablar for PHP](https://docs.ebuz.xyz/tablar-go/from-php)
- [Upgrading](https://docs.ebuz.xyz/tablar-go/upgrading)

Their text is in [docs/](docs/index.md). The site has a copy.

Components for forms, cards and dialogs will come in a separate package, tablar-kit-go.

## See it

```shell
scripts/demo.sh         # then open http://localhost:8000
```

The example app has a sign-in page, a dashboard, and a list of users that admins can edit and delete. It also shows every layout, light and dark, alerts and error pages. Sign in as `grace@example.com`, an admin, or `ada@example.com`, a member. The password is `password`. With `EXAMPLE_TOPBAR=dark scripts/demo.sh` the bar at the top is dark, and with `EXAMPLE_STICKY=1` it stays in view. Its SQLite database starts new each time.

The example is a module of its own in `example/`, so your app doesn't download it.

## Work on it

You need Go 1.27 or later.

```shell
scripts/check.sh        # everything CI checks for the Go code
go test -race ./...     # tests only
```

The browser tests open the example app in Chromium, Firefox and WebKit, on a desktop and a phone-sized screen. You need Node 24 for them:

```shell
scripts/check-browser.sh
```

`scripts/check-signin.sh` makes a new Laravel app, runs `laravel tablar:auth` in it, and tests the sign-in pages there. It needs Node and the [Laravel CLI](https://laravel.com/go/docs/installation). The tests are in `testdata/signin/` and `browser/signin/`.

`scripts/check-docs.sh` follows the guides in `docs/` in a new app, with the published version and the code word for word, and tests the result in the same browsers. It fails when a guide has code that `testdata/docs/follow.js` doesn't use, and when a link between the guides is dead.

WebKit is the engine of Safari, but it is not Safari itself. Look at a real Mac and iPhone too before a release.

Every week CI also tests with the newest Laravel Go, both the last release and the development branch. To do so yourself:

```shell
scripts/check-laravel.sh 0.x      # or latest, or v0.8.0
```

The files in `dist/` and `THIRD_PARTY_NOTICES.md` are built from `assets/`. To change them you also need Node 24:

```shell
cd assets
npm ci --ignore-scripts
npm run build           # then commit the result
```

[RELEASING.md](RELEASING.md) lists the steps of a release.

### Compare with PHP

The HTML should match the PHP package. `parity/cases` lists what is compared, and `parity/golden` holds the HTML that PHP gave. The Go tests read the saved files, so you need PHP 8.3 and Composer only to add a case or to follow a new PHP release:

```shell
cd parity/php
composer install --no-scripts
php render.php          # then commit the result
```

Differences we chose are explained in [parity/differences.md](parity/differences.md).

## Licence

MIT, see [LICENSE](LICENSE). The licences of the bundled libraries are in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
