# Alerts, page links and error pages

## Alerts

```html
{{define "content"}}
<div class="page-body"><div class="container-xl">
	{{template "tablar::alerts" .}}
	…
</div></div>
{{end}}
```

This shows what the previous request left behind:

```go
return web.Redirect("/users").With("success", "The user is saved.")
```

| Key | Alert |
| --- | --- |
| `message` | Blue, without a cross to close it |
| `success` | Green |
| `warning` | Orange |
| `error` | Red |

When a form is not valid, each of its errors gets a red alert too.

## Page links

Give the view a paginator, for example in the footer of a card:

```html
<div class="card-footer d-flex align-items-center">
	{{template "tablar::pagination" .Users}}
</div>
```

It works with every paginator of Laravel. One that counts its items also shows the page numbers and "Showing 11 to 20 of 95 entries". When everything fits on one page, the view prints nothing. To leave out the footer too, put `{{if gt .Users.LastPage 1}}` around it. A phone shows only the number of the current page.

The links keep only the number of the page. When the address has more, such as a search or a category, add `WithQueryString()` in the handler. Otherwise page 2 shows everything again:

```go
return web.View("products", map[string]any{"Products": products.WithQueryString()})
```

## Error pages

Laravel looks for a view named after the status, then for `4xx` or `5xx`. Add these two files to your app.

`resources/views/errors/4xx.html` keeps the layout around the message:

```html
{{template "tablar::page" .}}
{{define "content"}}{{template "tablar::error-message" .}}{{end}}
```

`resources/views/errors/5xx.html` stands alone, because the menu or the user could be what caused the error:

```html
{{template "tablar::errors.minimal" .}}
```

An app made by `laravel new` shows its error pages with React instead. To use yours, remove the line `ErrorPage: "Error",` from `bootstrap/app.go`.

Laravel sets the title of an error page itself, in English in every language. The message on the page is translated.

An address without a route has no session, so its 404 page shows the header of a guest, also to somebody who is signed in. To change that, give the web routes a fallback:

```go
route.Fallback(func(*web.Request) *web.Response { return web.Abort(404) })
```
