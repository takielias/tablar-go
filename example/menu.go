package main

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"

	tablar "github.com/takielias/tablar-go"
)

// The menu and the routes ask the same questions, because hiding a link doesn't
// protect its page.
var (
	signedIn  = auth.Ability[User](func(context.Context, *User) error { return nil })
	manageApp = auth.Ability[User](func(_ context.Context, user *User) error { return auth.Allow(user.Admin) })
	notAdmin  = auth.Ability[User](func(_ context.Context, user *User) error { return auth.Allow(!user.Admin) })
	guestOnly = auth.GuestAbility[User](func(_ context.Context, user *User) error { return auth.Allow(user == nil) })
)

func menu(base string) []tablar.Item {
	return []tablar.Item{
		{Text: "Sign in", Icon: "ti ti-login", Route: "login", Can: []tablar.Ability{guestOnly}},
		{Text: "Dashboard", Icon: "ti ti-home", Route: "dashboard", Can: []tablar.Ability{signedIn}},
		{Key: "users", Text: "Users", Icon: "ti ti-users", Route: "users.index", ActiveRoutes: []string{"users.*"}, Can: []tablar.Ability{signedIn}},
		{Key: "reports", Text: "Reports", Icon: "ti ti-chart-bar", Can: []tablar.Ability{signedIn}, Children: []tablar.Item{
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
			{Text: "403: not allowed", Route: "admin", Params: []any{"team"}, Can: []tablar.Ability{notAdmin}},
			{Text: "404: with a route", Route: "error", Params: []any{404}},
			{Text: "404: without a route", URL: base + "/nothing/here"},
			{Text: "500: broken", Route: "error", Params: []any{500}},
		}},
	}
}

// changeMenu changes the menu from code, as another package would.
func changeMenu(app *laravel.Registrar) error {
	tablar.MenuFor(app).
		AddAfter("users", tablar.Item{Text: "From code", Icon: "ti ti-code", Route: "code", Label: "Label", Can: []tablar.Ability{signedIn}}).
		PerRequest(func(ctx context.Context, m *tablar.Menu) error {
			if auth.Check(ctx) {
				m.AddIn("reports", tablar.Item{Text: "For " + auth.User[User](ctx).Name, Route: "reports", Params: []any{"mine"}})
			}

			return nil
		})

	return nil
}
