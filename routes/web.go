package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/deliveries"
	"app/handlers/demand"
	"app/handlers/home"
	"app/handlers/lookups"
	"app/handlers/orders"
	"app/handlers/sessions"
	"app/handlers/zones"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")
	route.Post("/lookups", lookups.Store).Middleware(middleware.ThrottlePerMinute(30).WithBucket("lookups"))
	route.Post("/orders", orders.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("orders"))
	route.Get("/orders/{token}", orders.Show).Name("orders.show")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy)
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/dashboard/demand/{z}/{x}/{y}", demand.Show)

		route.Get("/zones", zones.Index).Name("zones.index")
		route.Get("/zones/create", zones.Create)
		route.Post("/zones", zones.Store)
		route.Get("/zones/{zone}/edit", zones.Edit)
		route.Put("/zones/{zone}", zones.Update)
		route.Delete("/zones/{zone}", zones.Destroy)

		route.Get("/deliveries", deliveries.Index).Name("deliveries.index")
		route.Patch("/deliveries/{order}", deliveries.Update)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
