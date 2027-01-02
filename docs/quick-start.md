# Quick Start

This goes on with the app from [Installation](installation.md), and ends with a page, a menu and a form that works.

![The contact page of this guide, after the form was sent empty](https://docs.ebuz.xyz/tablar-go/contact-errors.png)

## Write the menu

In `bootstrap/app.go`, give Tablar a menu:

```go
tablar.New(func(c *tablar.Config) {
	c.Menu = []tablar.Item{
		{Text: "Home", Icon: "ti ti-home", URL: "/"},
		{Text: "Contact", Icon: "ti ti-mail", Route: "contact"},
	}
}),
```

## Add a page with a form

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

## Look at it

```shell
laravel dev
```

Open <http://localhost:8000/contact>, and send the form empty and filled in.

## Next

- [Sign-in Pages](login.md): a command that adds them, and protected pages
- [Layouts](layouts.md): all eleven
- [Menu](menu.md): levels, labels, and a test that finds wrong routes
- [Error pages](messages.md#error-pages) that look like the app
