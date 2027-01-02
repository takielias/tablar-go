# Tablar for Go

[![Latest Release](https://img.shields.io/github/v/release/takielias/tablar-go?color=blue&label=release&style=for-the-badge)](https://github.com/takielias/tablar-go/releases) [![Go](https://img.shields.io/badge/Go-1.27%2B-00ADD8?style=for-the-badge&logo=go)](https://pkg.go.dev/github.com/takielias/tablar-go) [![Stars](https://img.shields.io/github/stars/takielias/tablar-go?color=rgb%2806%20189%20248%29&label=stars&style=for-the-badge)](https://github.com/takielias/tablar-go) [![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge)](https://github.com/takielias/tablar-go/blob/v0.1.0/LICENSE)

**Tabler admin layouts for [Laravel Go](https://laravel.com/go).**

It is the Go version of [Tablar for PHP](https://docs.ebuz.xyz/laravel/tablar/), with the same look. You write pages as Go templates and the menu in Go.

> [!NOTE]
> This is an early version, and Laravel Go itself is still in beta. Until v1.0.0 a minor version may break something, so read [Upgrading](upgrading.md) before you update.

## What it does

- Eleven layouts, with the menu at the top or at the side
- A menu with any number of levels, permissions, labels and an active item
- Pages to sign in, register, reset a password and verify an email address
- Alerts, page links and error pages
- Light and dark, on phones and on large screens
- English and Bengali, and your own languages

Tabler, Bootstrap and the icons come with the package. Your app needs no Node for them.

## How it looks

![The dashboard of the example app, with the menu at the top](https://docs.ebuz.xyz/tablar-go/dashboard.png)

![The same dashboard in dark](https://docs.ebuz.xyz/tablar-go/dashboard-dark.png)

## Try the example app

There is no hosted demo. The example app starts with one command and needs only Go:

```shell
git clone https://github.com/takielias/tablar-go
cd tablar-go
scripts/demo.sh
```

Open <http://localhost:8000> and sign in as `grace@example.com`, an admin, or `ada@example.com`, a member. The password is `password`. The page "Parts" shows every layout, the alerts and the error pages.

## Not there yet

If you know Tablar for PHP, these are missing in v0.1.0:

- Pages that read from right to left. They are planned for v0.2.0
- A page to confirm a password, and pages for the profile and the settings
- Notifications
- The components and forms of Tablar Kit, which will be a separate package
- The starter kit, the CRUD generator, the Ajax builder, Livewire and the AI guidelines

[Coming from PHP](from-php.md) compares everything else.

## Links

- [Installation](installation.md)
- [Quick Start](quick-start.md)
- [Sign-in Pages](login.md)
- [Layouts](layouts.md)
- [Questions and mistakes](https://github.com/takielias/tablar-go/issues)
- [Licence](https://github.com/takielias/tablar-go/blob/v0.1.0/LICENSE): MIT
