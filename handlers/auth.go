package handlers

import (
	"errors"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func SignIn(r *web.Request) *web.Response {
	location, err := services.From(r).KeycloakAuth.AuthorizeURL(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Location(location)
}

func SignUp(r *web.Request) *web.Response {
	location, err := services.From(r).KeycloakAuth.RegisterURL(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Location(location)
}

func Callback(r *web.Request) *web.Response {
	profile, logoutURL, err := services.From(r).KeycloakAuth.Callback(r)
	if err != nil {
		slog.WarnContext(r, "Keycloak callback failed", "reason", err.Error())
		return web.Redirect("/").With("error", err.Error())
	}
	user, err := services.SyncUser(r, profile)
	if errors.Is(err, services.ErrEmailConflict) {
		return web.Redirect("/").With("error", services.ErrEmailConflict.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(services.LogoutKey)
	if logoutURL != "" {
		r.Session().Put(services.LogoutKey, logoutURL)
	}
	return auth.RedirectIntended("/dashboard")
}

func Logout(r *web.Request) *web.Response {
	destination, _ := r.Session().Value[string](services.LogoutKey)
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	if destination != "" {
		return inertia.Location(destination)
	}
	return web.Redirect("/").With("status", "Signed out")
}
