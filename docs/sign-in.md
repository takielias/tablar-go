# Sign in and sign out

Tablar has no ready-made sign-in page yet. Laravel does the hard part: it checks the password, slows down guessing and remembers the user. This guide adds a small page to the app from [install.md](install.md).

The route names `login`, `logout` and `dashboard` matter. Laravel sends guests to `login`, and Tablar's user menu signs out with `logout`.

## The page

`resources/views/login.html`:

```html
{{template "tablar::page" .}}

{{define "head"}}{{head "Sign in"}}{{end}}

{{define "header"}}{{""}}{{end}}

{{define "content"}}
<div class="container container-tight py-4">
    <form class="card card-md" method="POST" action="{{route "login"}}">
        {{csrfField}}
        <div class="card-body">
            <h1 class="card-title text-center mb-4">Sign in</h1>
            {{template "tablar::alerts" .}}
            <label class="form-label" for="email">Email address</label>
            <input class="form-control mb-3" id="email" name="email" type="email" value="{{old "email"}}" autocomplete="username" required>
            <label class="form-label" for="password">Password</label>
            <input class="form-control mb-3" id="password" name="password" type="password" autocomplete="current-password" required>
            <button class="btn btn-primary w-100">Sign in</button>
        </div>
    </form>
</div>
{{end}}
```

`handlers/login/login.go`:

```go
package login

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (c *credentials) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Email, rule.Required, rule.Email),
		rule.Field(&c.Password, rule.Required),
	)
}

func Show(*web.Request) *web.Response {
	return web.View("login", nil)
}

func SignIn(r *web.Request) *web.Response {
	form, err := r.Validate[credentials]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Email, form.Password, false); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func SignOut(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login")
}
```

The last argument of `auth.Attempt` is for a "remember me" checkbox.

## Protect pages

`resources/views/dashboard.html`, a page to protect:

```html
{{template "tablar::page" .}}

{{define "head"}}{{head "Dashboard"}}{{end}}

{{define "content"}}
<div class="page-header"><div class="container-xl"><h1 class="page-title">Dashboard</h1></div></div>
{{end}}
```

In `routes/web.go`, import `go.laravel.com/auth` and `app/handlers/login`, and add these routes above the fallback:

```go
route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
	route.Get("/login", login.Show).Name("login")
	route.Post("/login", login.SignIn)
})
route.Post("/logout", login.SignOut).Name("logout")

route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
	route.Get("/dashboard", func(*web.Request) *web.Response { return web.View("dashboard", nil) }).Name("dashboard")
})
```

Put every page that needs a user in the last group. A guest who opens one goes to the sign-in page, and comes back after signing in. For pages that only some users may see, check a [policy](menu.md#who-sees-an-item) too.

## The menu

`policies/policies.go`:

```go
package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// SignedIn allows every user.
var SignedIn = auth.Ability[models.User](func(context.Context, *models.User) error {
	return nil
})

// Guest allows visitors who are not signed in.
var Guest = auth.GuestAbility[models.User](func(_ context.Context, user *models.User) error {
	return auth.Allow(user == nil)
})
```

In `bootstrap/app.go`, import `context` and `app/policies`, and change the options of Tablar:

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

Open <http://localhost:8000/dashboard>.

Laravel's guides explain [authentication](https://laravel.com/go/docs/authentication), [forgotten passwords](https://laravel.com/go/docs/passwords) and [checking email addresses](https://laravel.com/go/docs/verification).
