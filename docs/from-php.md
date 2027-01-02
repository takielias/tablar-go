# Coming from PHP

For people who know [Tablar for PHP](https://docs.ebuz.xyz/laravel/tablar/). The pages look the same and most of the HTML is the same. [parity/differences.md](../parity/differences.md) lists every difference and why.

What is different to work with:

- You don't install or publish files, and you don't need Vite. The CSS, JavaScript and icons come with the package.
- Options are Go code in `bootstrap/app.go`, not `config/tablar.php`. A mistake stops the app at startup.
- `@extends('tablar::page')` with `@section('content')` becomes `{{template "tablar::page" .}}` with `{{define "content"}}`.
- Permissions in the menu are policies and not names.

## Options

| `config/tablar.php` | Go |
| --- | --- |
| `title`, `title_prefix`, `title_postfix` | `APP_NAME` in `.env`, and `{{head "Users"}}` in a page |
| `logo`, `logo_img_alt` | `Brand.Logo`, `Brand.DarkLogo` and `Brand.Name` |
| `dashboard_url` | `Brand.URL` |
| `layout` | `Layout`, with the same names. `rtl` comes in v0.2.0, as an option for every layout |
| `@extends('tablar::page', ['layout' => 'fluid'])` | `{{define "layout"}}fluid{{end}}` in the view, or `tablar.UseLayout` in the handler |
| `layout_light_sidebar` | `SidebarTheme` |
| `layout_light_topbar` | `TopbarTheme`, in every layout with a bar at the top |
| `layout_enable_top_header` | `SidebarHeader`, now on by default |
| `sticky_top_nav_bar` | `StickyTop` |
| `classes_body` | `BodyClass` |
| `current_version` | `Version` |
| `header_buttons`, `footer_buttons` | `HeaderButtons`, `FooterButtons`, empty by default |
| `profile_url`, `setting_url`, `logout_url` | `UserLinks` |
| `menu` | `Menu`, see [Menu](menu.md#coming-from-php) |
| `filters` | `Can`, `Active` and `tablar.MenuFor`, see [Permission](permission.md) and [Menu](menu.md) |
| `display_alert` | Put `{{template "tablar::alerts" .}}` where you want the alerts |
| `vite` | `ViteEntries`, only for files of your own |
| `views_path` | A file in `resources/views/vendor/tablar` |
| `bottom_title`, `use_route_url` | Not needed |
| `enable_notifications` | Not there yet |
| `auth_logo`, `login_url`, `register_url`, `password_reset_url`, `password_email_url` | The sign-in page shows `c.Brand` and finds the other pages by the names of their routes. [Sign-in Pages](login.md) tells how to add them |
| The controllers of `Auth::routes()` | `laravel tablar:auth` writes handlers and routes into your app. The route `verification.resend` is now `verification.send`. There is no page to confirm a password in v0.1.0 |
| `livewire` | Not there |

## Commands

| PHP | Go |
| --- | --- |
| `laravel new --using=takielias/tablar-starter-kit` | Not there. Follow [Installation](installation.md) |
| `tablar:install`, `tablar:export-config`, `tablar:export-assets`, `tablar:export-js` | Not needed |
| `tablar:install --with-auth`, `tablar:export-auth` | `laravel tablar:auth`, without the pages for the profile and the settings |
| `tablar:export-views` | `laravel vendor:publish tablar <view>`, one view at a time |
| `tablar:update` | `go get`, see [Upgrading](upgrading.md) |
| `tablar:doctor` | Not there. A wrong option stops the app, and `tablar.CheckMenu` [tests the menu](menu.md#items) |

## Not there

| PHP | Go |
| --- | --- |
| The layout `rtl` | Planned for v0.2.0 |
| The page to confirm a password | Not yet. Use `auth.RequirePassword` with a page of your own |
| The pages for the profile and the settings | Your own, [named `profile` and `settings`](customization.md#user-menu) |
| Notifications, the bell in the header | Not yet |
| Tablar Kit: `<x-input>`, `<x-card>`, `<x-modal>`, the form builder, the data table and the others | A separate package that isn't ready. Until then, use [plain HTML](forms.md) |
| The CRUD generator and the Ajax builder | Not there |
| Laravel Permission and Laratrust | PHP packages. Use [policies](permission.md#roles) |
| Livewire | A PHP package |
| The guidelines and skills for AI tools | Not there |
