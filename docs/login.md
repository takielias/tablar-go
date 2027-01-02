# Sign-in Pages

Tablar has the sign-in pages, and a command that writes the handlers and routes for them into your app. Laravel does the hard part: it checks the password, slows down guessing and remembers the user. This goes on with the app from the [Quick Start](quick-start.md).

![The page to sign in](https://docs.ebuz.xyz/tablar-go/sign-in.png)

## Add them

```shell
laravel tablar:auth
```

This writes some files, which are yours to change:

| File | What it has |
| --- | --- |
| `handlers/signin/login.go` | Signing in, with "remember me", and signing out |
| `handlers/signin/register.go` | Making an account |
| `handlers/signin/password.go` | Asking for a link to reset a password, and choosing a new one |
| `handlers/signin/verify.go` | Checking that an email address belongs to the user |
| `models/user_mail.go` | The methods `MailAddress`, `HasVerifiedEmail` and `EmailForVerification` of `User`. Those that your `User` has are left out |
| `routes/auth.go` | The routes, which have the names that Laravel and Tablar look for, such as `login` and `password.reset` |

The command doesn't change your own files. It tells you what to add: this line in the function `Web` in `routes/web.go`, above `route.Fallback`:

```go
Auth(route)
```

If you don't want everybody to make an account, remove `handlers/signin/register.go` and its two lines in `routes/auth.go`. Without `handlers/signin/verify.go` you can leave out the verification: remove its routes too, and the call to `auth.SendVerificationLink` in `register.go`. A link to a page shows only when the app has its route.

The command never overwrites or deletes a file. When something is in the way, such as another `routes/auth.go`, it names it and writes nothing. You can run it twice: when all files are there, it changes nothing.

It writes no pages for the profile and the settings, as `tablar:export-auth` does for PHP. The user menu links to yours when you have them.

## The pages

| Page | Route |
| --- | --- |
| Sign in | `login` |
| Register | `register` |
| Forgot password | `password.request` |
| New password | `password.reset` |
| Verify your email address | `verification.notice` |

![The page to register](https://docs.ebuz.xyz/tablar-go/register.png)

![The page for a forgotten password](https://docs.ebuz.xyz/tablar-go/forgot-password.png)

![The page to choose a new password](https://docs.ebuz.xyz/tablar-go/new-password.png)

![The page that asks to verify an email address](https://docs.ebuz.xyz/tablar-go/verify-email.png)

## Protect pages

`resources/views/dashboard.html`, a page to protect:

```html
{{template "tablar::page" .}}

{{define "head"}}{{head "Dashboard"}}{{end}}

{{define "content"}}
<div class="page-header"><div class="container-xl"><h1 class="page-title">Dashboard</h1></div></div>
<div class="page-body"><div class="container-xl">{{template "tablar::alerts" .}}</div></div>
{{end}}
```

In `routes/web.go`, import `go.laravel.com/auth`, and add this below `Auth(route)`:

```go
route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
	route.Get("/dashboard", func(*web.Request) *web.Response { return web.View("dashboard", nil) }).Name("dashboard")
})
```

Put every page that needs a user in this group. A guest who opens one goes to the sign-in page, and comes back after signing in. Others go to the route `dashboard`, or to `/` when the app has no such route. Registering sends an email with a link, which proves that the address belongs to the user. To keep a page closed until the user opens that link, add `auth.RequireVerifiedEmail{}` to its route:

```go
route.Get("/orders", orders.Index).Middleware(auth.RequireVerifiedEmail{})
```

For pages that only some users may see, check a [policy](permission.md) too.

## The menu

Write the two policies `SignedIn` and `Guest` from [Permission](permission.md#guests-and-users). In `bootstrap/app.go`, import `context` and `app/policies`, and change the options of Tablar:

```go
tablar.New(func(c *tablar.Config) {
	c.Menu = []tablar.Item{
		{Text: "Dashboard", Icon: "ti ti-home", Route: "dashboard", Can: []tablar.Ability{policies.SignedIn}},
		{Text: "Contact", Icon: "ti ti-mail", Route: "contact"},
		{Text: "Sign in", Icon: "ti ti-login", Route: "login", Can: []tablar.Ability{policies.Guest}},
	}
	c.User = func(ctx context.Context) tablar.UserInfo {
		user := auth.User[models.User](ctx)

		return tablar.UserInfo{Name: user.Name, Subtitle: user.Email}
	}
}),
```

`c.User` fills the user menu, where "Log Out" is. An item without `Can` is for everybody. `Can` only hides the link: the routes above protect the page.

## Try it

The seeder of a new app makes a user, `test@example.com` with the password `password`:

```shell
laravel db:seed
laravel dev
```

Open <http://localhost:8000/dashboard>. Sign out, choose "Forgot password?" and enter the same address. A new app sends no email, but prints it in the terminal, where you find the link.

## Email

To send the emails for real, [set up a mailer](https://laravel.com/go/docs/mail). Laravel puts them in the [queue](https://laravel.com/go/docs/queues), so a server needs a worker next to the app. `laravel dev` starts one. Don't use `QUEUE_CONNECTION=sync` on a server: the page for a forgotten password then takes longer when there is an account, which tells a stranger that there is one.

Set `APP_ENV=production` and `APP_URL` on a server. Laravel then answers only for that address, so nobody can make a link in an email lead to another site.

## Change a page

The pages show the logo or the name of the app from [`c.Brand`](customization.md#options), and are in English and Bengali.

To add something below the sign-in form, make a view that fills the block `below`, such as `resources/views/login.html`, and show it in `ShowLogin` with `web.View("login", nil)`:

```html
{{template "tablar::auth.login" .}}

{{define "below"}}<p class="text-center mt-3">Ask Ada for an account.</p>{{end}}
```

To change more, copy the view of the package, and edit the copy in `resources/views/vendor/tablar/auth/`:

```shell
laravel vendor:publish tablar auth.login
```

A page of your own can have the same look without navigation. Start it with `{{template "tablar::auth.page" .}}` and fill the blocks `head` and `content`. It shows the message in the session with the name `success` or `error`.

## What is safe, and what is up to you

- A wrong password and an unknown account get the same answer. After five mistakes in a minute, signing in to that account from that network has to wait.
- The page for a forgotten password gives the same answer whether there is an account or not. The page to register can't: it has to say when an address is taken.
- A link to reset a password works once and for one hour. A new password signs the user out on every device.
- A link to verify an address works for an hour, and only for the user who got it, at that address.
- One visitor can send the form to register and the one for a new password ten times a minute, and ask for a link of either kind six times. After that they see error 429. The numbers are in `routes/auth.go`.
- Signing in starts a new session. Signing out ends it, and makes the "remember me" cookies of this user useless on every device. Other devices stay signed in until their session ends.
- Every form has a CSRF token. A password is never shown again after a mistake. The pages work with a [strict Content Security Policy](running.md#content-security-policy).
- Behind a proxy, tell Laravel [which proxies to trust](https://laravel.com/go/docs/middleware#trusting-proxies). Otherwise all visitors seem to come from one network, and share the limits.
- There is no page yet to confirm the password before something important. Until then, use [`auth.RequirePassword`](https://laravel.com/go/docs/authentication#password-confirmation) with a page of your own.
