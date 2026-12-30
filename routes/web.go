package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers"
	"app/handlers/account"
	"app/handlers/accountemails"
	"app/handlers/contact"
	"app/handlers/sessions"
	"app/services"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", handlers.Home).Name("home")
	route.Get("/auth/keycloak/redirect", handlers.SignIn).Name("login")
	route.Get("/auth/keycloak/register", handlers.SignUp).Name("register")
	route.Get("/auth/keycloak/callback", handlers.Callback)
	route.Get(services.ActionCallbackPath, account.Callback)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", handlers.Logout)
		route.Get("/account", account.Index)
		route.Post("/account/actions", account.Store)
		route.Post("/account/email", accountemails.Store)
		route.Get("/contact/signature", contact.Index)
		route.Post("/contact/signature", contact.Store)
		route.Get("/sessions", sessions.Index)
		route.Post("/sessions/{session}/revoke", sessions.Destroy)
		route.Get("/dashboard", handlers.Dashboard).Name("dashboard")
		route.Get("/events", handlers.Events)
		route.Get("/signature", handlers.Signature)
		route.Get("/profile", handlers.Profile)
		route.Patch("/profile", handlers.UpdateProfile)
	})

	route.Fallback(notFound)
}
