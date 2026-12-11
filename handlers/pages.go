package handlers

import (
	"fmt"
	"io"
	"strings"

	"app/models"
	"app/services"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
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
	user := *models.CurrentUser(r)
	if user.Image != nil && *user.Image != "" && !strings.HasPrefix(*user.Image, "http://") && !strings.HasPrefix(*user.Image, "https://") {
		imageURL := services.From(r).Pictures.PublicURL(*user.Image)
		user.Image = &imageURL
	}
	return inertia.Render("Picture", inertia.Props{"user": user})
}

type profileInput struct {
	Image *web.Upload `json:"image"`
}

func (f *profileInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Image, rule.Required, rule.Mimes("jpg", "jpeg", "png", "gif"), rule.Max(10240)))
}

func UpdateProfile(r *web.Request) *web.Response {
	form, err := r.Validate[profileInput]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user.KeycloakID == nil || *user.KeycloakID == "" {
		return web.Abort(403)
	}
	file, err := form.Image.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	original, err := io.ReadAll(io.LimitReader(file, 10<<20))
	if err != nil {
		return web.Fail(err)
	}
	resized, err := services.ResizeJPEG(original)
	if err != nil {
		return web.Fail(err)
	}
	key := fmt.Sprintf("%d.jpg", user.ID)
	attribute := fmt.Sprintf("%s?v=%d", key, date.Now(r).UnixNano())
	if err := services.From(r).Pictures.Store(r, key, resized); err != nil {
		return web.Fail(err)
	}
	imageURL := services.From(r).Pictures.PublicURL(attribute)
	if err := services.From(r).KeycloakAdmin.UpdatePicture(r, *user.KeycloakID, attribute); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"image": &imageURL}); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "Profile picture updated")
}
