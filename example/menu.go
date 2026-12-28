package main

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"

	tablar "github.com/takielias/tablar-go"
)

// Only admins may open the admin pages. The menu and the routes both ask this,
// because hiding a link doesn't protect its page.
var manageApp = auth.Ability[User](func(_ context.Context, user *User) error { return auth.Allow(user.Admin) })

var menu = []tablar.Item{
	{Text: "Dashboard", Icon: "ti ti-home", Route: "dashboard"},
	{Key: "users", Text: "Users", Icon: "ti ti-users", Route: "users.index", ActiveRoutes: []string{"users.*"}},
	{Key: "reports", Text: "Reports", Icon: "ti ti-chart-bar", Children: []tablar.Item{
		{Text: "Sales", Children: []tablar.Item{
			{Text: "This month", Icon: "ti ti-calendar", Route: "reports", Params: []any{"month"}},
			{Text: "By country", Icon: "ti ti-map-pin", Route: "reports", Params: []any{"country"}},
		}},
		{Text: "Visitors", Route: "reports", Params: []any{"visitors"}, Label: "New", LabelColor: "green"},
	}},
	{Key: "admin", Text: "Admin", Icon: "ti ti-shield-lock", IconColor: "red", Can: []tablar.Ability{manageApp}, Children: []tablar.Item{
		{Text: "Team", Route: "admin", Params: []any{"team"}},
		{Text: "Billing", Route: "admin", Params: []any{"billing"}},
	}},
	{Text: "Parts", Icon: "ti ti-puzzle", Route: "parts"},
	{Text: "Error pages", Icon: "ti ti-alert-triangle", Children: []tablar.Item{
		{Text: "403: not allowed", URL: "/admin/team", Can: []tablar.Ability{notAdmin}},
		{Text: "404: with a route", URL: "/error/404"},
		{Text: "404: without a route", URL: "/nothing/here"},
		{Text: "500: broken", URL: "/error/500"},
	}},
}

var notAdmin = auth.GuestAbility[User](func(_ context.Context, user *User) error { return auth.Allow(user == nil || !user.Admin) })

// changeMenu changes the menu from code, as another package would.
func changeMenu(app *laravel.Registrar) error {
	tablar.MenuFor(app).
		AddAfter("users", tablar.Item{Text: "From code", Icon: "ti ti-code", Route: "code", Label: "Label"}).
		PerRequest(func(ctx context.Context, m *tablar.Menu) error {
			if auth.Check(ctx) {
				m.AddIn("reports", tablar.Item{Text: "For " + auth.User[User](ctx).Name, Route: "reports", Params: []any{"mine"}})
			}

			return nil
		})

	return nil
}
