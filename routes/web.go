package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", handlers.Home).Name("login")
	route.Get("/auth/keycloak/redirect", handlers.SignIn)
	route.Get("/auth/keycloak/callback", handlers.Callback)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", handlers.Logout)
		route.Get("/dashboard", handlers.Dashboard).Name("dashboard")
		route.Get("/events", handlers.Events)
		route.Get("/signature", handlers.Signature)
		route.Get("/profile", handlers.Profile)
		route.Patch("/profile", handlers.UpdateProfile)
	})

	route.Fallback(notFound).Without(middleware.ValidateCSRFToken{})
}
