# The menu

The menu is a list of items in Go. Every layout shows it: in the bar at the top, or in the sidebar.

```go
tablar.New(func(c *tablar.Config) {
	c.Menu = []tablar.Item{
		{Text: "Home", Icon: "ti ti-home", Route: "home"},
		{Text: "Users", Icon: "ti ti-users", Route: "users.index", ActiveRoutes: []string{"users.*"}},
		{Text: "Reports", Icon: "ti ti-chart-bar", Children: []tablar.Item{
			{Text: "Sales", Children: []tablar.Item{
				{Text: "This month", Route: "reports.show", Params: []any{"month"}},
			}},
			{Text: "Visitors", URL: "/reports/visitors", Label: "New", LabelColor: "green"},
		}},
		{Text: "Billing", Icon: "ti ti-lock", Route: "billing", Can: []tablar.Ability{policies.ManageBilling()}},
	}
})
```

## Items

| Field | Effect |
| --- | --- |
| `Text` | What the visitor reads. It is required, and translated like `{{__ "Text"}}` |
| `Route`, `Params` | The name of a route, and its parameters as the `route` template function takes them |
| `URL` | A path such as `/users` or a full address, for an item without a `Route` |
| `Children` | Items that open below this one, at any depth. The address of the item itself can't be clicked then |
| `Icon`, `IconColor` | The classes of a [Tabler icon](https://tabler.io/icons), such as `ti ti-users`, and a Tabler color, such as `red`. At the first level an item without an icon gets a default one |
| `Label`, `LabelColor` | A short text beside the item. The default color is `primary` |
| `Active`, `ActiveRoutes` | More pages on which the item is active, see below |
| `Can` | Who sees the item, see below |
| `Key` | A name for code that changes the menu, see below |
| `Target`, `ID`, `Class` | Attributes of the item |
| `Attrs` | Other attributes, such as `map[string]any{"data-help": "users"}`. `true` gives an attribute without a value, `false` leaves it out |

The app doesn't start when an item has a mistake that can be seen without its routes: no text, no address, a `javascript:` address, an event handler in `Attrs`, a bad pattern, or a key that another item has. Every value is escaped.

An unknown route is only found when the menu is shown. Find it in a test instead:

```go
func TestMenu(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options())
	if err := tablar.CheckMenu(client.Context()); err != nil {
		t.Error(err)
	}
}
```

## The active item

An item is active on its own address, and when one of its children is. To make it active on other pages too, give patterns, in which `*` stands for any text:

```go
{Text: "Users", Route: "users.index", ActiveRoutes: []string{"users.*"}}
{Text: "Users", URL: "/users", Active: []string{"users/*", "invitations?status=open"}}
{Text: "Posts", URL: "/posts", Active: []string{`regex:^posts/[0-9]+$`}}
```

**Addresses with a query.** An item fits a page when the page has everything in the item's query. The page may have more, such as `page=2`. When several items fit, the one with the longest query wins:

```go
{Text: "Products", URL: "/products"}
{Text: "Office", URL: "/products?category=office"}
```

| Page | Active item |
| --- | --- |
| `/products`, `/products?sort=name` | Products |
| `/products?category=office`, `/products?category=office&page=2` | Office |

Patterns are for other pages: they don't make Products active on the page of Office. A pattern with a query is compared with the whole query of the page, so end it with `*` to allow more.

After `regex:` comes a [Go regular expression](https://pkg.go.dev/regexp/syntax), which has no look-ahead. It is matched against the path without its first slash.

## Who sees an item

`Can` takes the same policies as `auth.Authorize` and the `can` template function. The visitor sees the item when at least one allows it. An item without `Can` is for everybody. When a visitor may see none of the children, the parent is hidden too.

```go
var manageUsers = auth.Ability[models.User](func(_ context.Context, user *models.User) error {
	return auth.Allow(user.Admin)
})

{Text: "Admin", Can: []tablar.Ability{manageUsers}, Children: …}
```

When a policy fails with an error, for example because the database is down, the page fails too. The item is never shown by accident.

> **Hiding a link does not protect its page.** Anyone can type the address. Check the same policy in the route or its handler:
>
> ```go
> if err := auth.Authorize(r, manageUsers); err != nil {
> 	return web.Fail(err)
> }
> ```

### Pages without a route

An address that no route has skips the `web` middleware, so nobody knows who the visitor is. Its 404 page then hides every item with `Can`, also from a signed-in admin. A fallback route prevents this:

```go
route.Fallback(func(*web.Request) *web.Response { return web.Abort(404) })
```

For error 500, use a page that stands alone, `tablar::errors.minimal`. When the menu itself is what failed, a page with the menu would fail again.

## Change the menu in code

A package, or another part of the app, can change the menu at startup. Do it in `Options.Register` or in the `Register` method of a package:

```go
func (b *Backups) Register(app *laravel.Registrar) error {
	tablar.MenuFor(app).
		AddIn("admin", tablar.Item{Key: "backups", Text: "Backups", Route: "backups"}).
		Remove("reports")

	return nil
}
```

| Method | Effect |
| --- | --- |
| `Add(items…)` | Adds items at the end |
| `AddBefore(key, items…)`, `AddAfter(key, items…)` | Adds items beside the one with the key, at any level |
| `AddIn(key, items…)` | Adds items at the end of its children |
| `Remove(key)` | Removes the item and its children |
| `Has(key)` | Reports whether there is such an item |
| `PerRequest(func)` | Changes the menu for one page, see below |

The changes come after `Config.Menu`, in the order in which the packages are listed. When no item has the key, nothing happens, because the item may belong to a package that isn't installed. An item with a key and no address is hidden until something is added in it.

For items that depend on the visitor or on data, use `PerRequest`. It runs for each page that shows the menu, on a copy that belongs to that page:

```go
tablar.MenuFor(app).PerRequest(func(ctx context.Context, m *tablar.Menu) error {
	id := auth.ID(ctx)
	if id == "" {
		return nil // a guest, or a page without a route
	}
	projects, err := projectsOf(ctx, id)
	if err != nil {
		return err // stops the page
	}
	for _, project := range projects {
		m.AddIn("projects", tablar.Item{Text: project.Name, Route: "projects.show", Params: []any{project.ID}})
	}

	return nil
})
```

It runs often, so cache what is slow. `auth.User` panics on a page without a route; `auth.ID` doesn't.

## Keyboard and screen readers

Items with children are buttons: Tab reaches them, Enter and Space open them, the arrow keys move between the children and Escape closes them. Screen readers hear whether they are open, the name of each group and which link is the current page. In the sidebar, the way to the current page starts open.

## Coming from PHP

| PHP | Go |
| --- | --- |
| `'text' => 'Users'` | `Text: "Users"` |
| `'route' => ['users.show', ['user' => 7]]` | `Route: "users.show", Params: []any{"user", 7}` |
| `'submenu' => [...]` | `Children: []tablar.Item{...}` |
| `'active' => ['users*', 'regex:@^posts/[0-9]+$@']` | `Active: []string{"users*", "regex:^posts/[0-9]+$"}` |
| `'can' => 'manage-users'` | `Can: []tablar.Ability{manageUsers}` |
| `'classes'`, `'data' => ['help' => 'x']` | `Class`, `Attrs: map[string]any{"data-help": "x"}` |
| `'text' => 'users'` with `menu.users` in a language file | `Text: "Users"` with `"Users"` in `lang/bn.json` |
| A listener for `BuildingMenu` | `MenuFor(app)` at startup, or `PerRequest` |
| `header`, `search` and widget items, which the PHP views never show | Not there |
