package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// pages adds a page that needs a user.
func pages(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", func(*web.Request) *web.Response { return web.View("dashboard", nil) }).Name("dashboard")
	})
}
