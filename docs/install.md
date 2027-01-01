# Install

These steps start with a new Laravel Go app and end with a page, a menu and a form that works. In an app you already have, skip step 1. You need Go 1.27 or later and the [Laravel CLI](https://laravel.com/go/docs/installation).

## 1. Make an app

```shell
laravel new shop --go
cd shop
```

A new app expects a PostgreSQL database. To use SQLite instead, follow [Laravel's installation guide](https://laravel.com/go/docs/installation). Then create the tables:

```shell
laravel migrate
```

## 2. Add the package

```shell
go get github.com/takielias/tablar-go
```

In `bootstrap/app.go`, import it by the name `tablar`:

```go
tablar "github.com/takielias/tablar-go"
```

Then add it to the options, with a menu:

```go
func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			tablar.New(func(c *tablar.Config) {
				c.Menu = []tablar.Item{
					{Text: "Home", Icon: "ti ti-home", URL: "/"},
					{Text: "Contact", Icon: "ti ti-mail", Route: "contact"},
				}
			}),
		},

		// … what was there already
	}
}
```

## 3. Add a page with a form

`resources/views/contact.html`:

```html
{{template "tablar::page" .}}

{{define "head"}}{{head "Contact"}}{{end}}

{{define "content"}}
<div class="page-header"><div class="container-xl"><h1 class="page-title">Contact</h1></div></div>
<div class="page-body">
    <div class="container-xl">
        {{template "tablar::alerts" .}}
        <form class="card" method="POST" action="{{route "contact"}}">
            {{csrfField}}
            <div class="card-body">
                <label class="form-label" for="email">Email address</label>
                <input class="form-control mb-3" id="email" name="email" value="{{old "email"}}">
                <label class="form-label" for="message">Message</label>
                <textarea class="form-control" id="message" name="message">{{old "message"}}</textarea>
            </div>
            <div class="card-footer text-end"><button class="btn btn-primary">Send</button></div>
        </form>
    </div>
</div>
{{end}}
```

`handlers/contact/contact.go`:

```go
package contact

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type message struct {
	Email   string `json:"email"`
	Message string `json:"message"`
}

func (m *message) Rules() validation.Rules {
	return validation.For(m,
		rule.Field(&m.Email, rule.Required, rule.Email),
		rule.Field(&m.Message, rule.Required),
	)
}

func Show(*web.Request) *web.Response {
	return web.View("contact", nil)
}

func Send(r *web.Request) *web.Response {
	form, err := r.Validate[message]()
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("contact").With("success", "Thank you, we will write to "+form.Email+".")
}
```

In `routes/web.go`, import `app/handlers/contact` and add the routes above the fallback:

```go
route.Get("/contact", contact.Show).Name("contact")
route.Post("/contact", contact.Send)
```

## 4. Show error pages with the layout

Add two views. `resources/views/errors/4xx.html`:

```html
{{template "tablar::page" .}}
{{define "content"}}{{template "tablar::error-message" .}}{{end}}
```

`resources/views/errors/5xx.html`:

```html
{{template "tablar::errors.minimal" .}}
```

A new app shows its error pages with React, and that comes first. To use the views above, remove this line from `bootstrap/app.go`:

```go
ErrorPage: "Error",
```

## 5. Look at it

```shell
laravel dev
```

Open <http://localhost:8000/contact>. While `APP_DEBUG` is `true`, error 500 shows Laravel's debug page and not yours.

## Next

- [Sign-in pages](sign-in.md): a command that adds them, protected pages, and the menu for guests and users.
- [Layouts](layouts.md): all eleven, the logo, the user menu, languages and your own views.
- [The menu](menu.md): levels, permissions, and a test that finds wrong routes.
- [Alerts, page links and error pages](messages.md)
- [Forms and dialogs](forms.md)
- [Run it](running.md): files, an app below a path, and a Content Security Policy.
- [Coming from Tablar for PHP](from-php.md)
