# Permission

> [!CAUTION]
> Hiding a link does not protect its page. Anyone can type the address, so [protect the route](#protect-the-page) too.

`Can` takes the same policies as `auth.Authorize` and the `can` template function. The visitor sees the item when at least one allows it. An item without `Can` is for everybody. When a visitor may see none of the children, the parent is hidden too.

When a policy fails with an error, for example because the database is down, the page fails too. The item is never shown by accident.

## Guests and users

Two policies are enough for most menus. `policies/policies.go`:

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

Use them like this, after you import `app/policies`:

```go
{Text: "Dashboard", Icon: "ti ti-home", Route: "dashboard", Can: []tablar.Ability{policies.SignedIn}},
{Text: "Sign in", Icon: "ti ti-login", Route: "login", Can: []tablar.Ability{policies.Guest}},
```

## Roles

Laravel Permission and Laratrust are packages for PHP. Here a role is a field of your `User`, and a policy reads it. For admins, add a field `Admin bool` to `models/user.go`, a column `admin` to the table, and this to `policies/policies.go`:

```go
// ManageUsers allows admins.
var ManageUsers = auth.Ability[models.User](func(_ context.Context, user *models.User) error {
	return auth.Allow(user.Admin)
})
```

Only admins then see this item and what is in it:

```go
{Text: "Admin", Icon: "ti ti-shield-lock", Can: []tablar.Ability{policies.ManageUsers}, Children: []tablar.Item{
	{Text: "Users", Route: "users.index"},
}},
```

## Protect the page

Check the same policy in the handler:

```go
if err := auth.Authorize(r, policies.ManageUsers); err != nil {
	return web.Fail(err)
}
```

A page that only needs a user belongs in a [group of routes](login.md#protect-pages) with `auth.Authenticate{}`.

## Pages without a route

An address that no route has skips the `web` middleware, so nobody knows who the visitor is. Its 404 page then hides every item with `Can`, also from a signed-in admin. A fallback route prevents this:

```go
route.Fallback(func(*web.Request) *web.Response { return web.Abort(404) })
```

For error 500, use a page that stands alone, `tablar::errors.minimal`. When the menu itself is what failed, a page with the menu would fail again.
