package handlers

import (
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Home(*web.Request) *web.Response {
	return inertia.Render("Home", inertia.Props{
		"health": inertia.Props{"status": "connected", "framework": "Laravel Go", "version": laravel.Version},
	})
}

func Dashboard(r *web.Request) *web.Response {
	return inertia.Render("Dashboard", inertia.Props{"message": "This is private", "user": models.CurrentUser(r)})
}

func Signature(r *web.Request) *web.Response {
	hash := models.CurrentUser(r).Hash
	var signatureURL *string
	if hash != nil && *hash != "" {
		u := "https://signature.getjanus.eu/v1/" + *hash + ".svg"
		signatureURL = &u
	}
	return inertia.Render("Signature", inertia.Props{"hash": hash, "signatureUrl": signatureURL})
}

func Profile(r *web.Request) *web.Response {
	return inertia.Render("Profile", inertia.Props{"user": models.CurrentUser(r)})
}

type profileInput struct {
	Image *string `json:"image"`
}

func (f *profileInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Image, rule.URL, rule.Max(2048)))
}

func UpdateProfile(r *web.Request) *web.Response {
	form, err := r.Validate[profileInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, models.CurrentUser(r), db.Values{"image": form.Image}); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "Profile picture updated")
}
