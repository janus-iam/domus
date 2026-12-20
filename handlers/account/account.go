package account

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func subject(r *web.Request) string {
	user := models.CurrentUser(r)
	if user == nil || user.KeycloakID == nil {
		return ""
	}
	return *user.KeycloakID
}

func Index(r *web.Request) *web.Response {
	id := subject(r)
	if id == "" {
		return web.Abort(http.StatusForbidden)
	}
	reasons, credentials, plainEmail, signInStatus := services.From(r).KeycloakAdmin.AccountOptions(r, id)
	return inertia.Render("Account", inertia.Props{
		"disabledReasons": reasons,
		"credentials":     credentials,
		"plainEmail":      plainEmail,
		"signInStatus":    signInStatus,
	}).WithHeader("Cache-Control", "no-store")
}

func Store(r *web.Request) *web.Response {
	id := subject(r)
	if id == "" {
		return web.Abort(http.StatusForbidden)
	}
	input, err := r.Bind[services.AccountAction]()
	if err != nil {
		return web.Fail(err)
	}
	location, pending, err := services.From(r).StartAccountAction(r, id, input)
	switch {
	case errors.Is(err, services.ErrInvalidAction):
		return web.Abort(http.StatusUnprocessableEntity)
	case errors.Is(err, services.ErrCredential):
		return web.Abort(http.StatusNotFound)
	case err != nil:
		return web.Redirect("/account").With("error", services.ErrDisabledAction.Error())
	}
	if input.Action == "delete_account" {
		if err := auth.LogoutCurrentDevice(r); err != nil {
			return web.Fail(err)
		}
		inertia.ClearHistory(r)
	}
	r.Session().Put(services.ActionSessionKey, pending)
	return inertia.Location(location).WithHeader("Cache-Control", "no-store")
}

// Do not send a guest through login with an authorization code in the
// intended URL. A deletion cancellation can return after local sign-out.
func Callback(r *web.Request) *web.Response {
	id := subject(r)
	message := services.From(r).FinishAccountAction(r, id)
	var response *web.Response
	if id == "" {
		response = web.Redirect("/").With("error", message)
	} else {
		inertia.Flash(r, "accountNotice", message)
		response = web.Redirect("/account")
	}
	return response.WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer")
}
