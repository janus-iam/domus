package accountemails

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type plainEmailInput struct {
	Email string `json:"email"`
}

func (f *plainEmailInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.KeycloakID == nil || *user.KeycloakID == "" {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[plainEmailInput]()
	if err != nil {
		return web.Fail(err)
	}
	email := strings.TrimSpace(form.Email)
	admin := services.From(r).KeycloakAdmin
	if _, ok := admin.PlainEmail(r, *user.KeycloakID); !ok {
		return web.Redirect("/account").With("error", "Domus could not update your email address.")
	}
	if err := admin.UpdatePlainEmail(r, *user.KeycloakID, email); err != nil {
		return web.Redirect("/account").With("error", "Domus could not update your email address.")
	}
	if got, ok := admin.PlainEmail(r, *user.KeycloakID); !ok || got != email {
		return web.Redirect("/account").With("error", "Domus could not verify the email change. Check your account in Keycloak.")
	}
	if err := model.Update(r, user, db.Values{"plain_email": &email}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "accountNotice", "Your email address was updated.")
	return web.Redirect("/account")
}
