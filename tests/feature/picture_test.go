package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPictureAndSignature(t *testing.T) {
	c := tests.New(t)
	user := c.Create(factories.User, func(u *models.User) {
		u.Hash = new("abc123")
	})
	browser := c.ActingAs(&user)
	browser.Get("/signature").AssertOK().AssertInertia("Signature").AssertProp("hash", "abc123").
		AssertPropMissing("signatureUrl")
	browser.Get("/profile").AssertOK().AssertInertia("Picture").AssertProp("user.email", user.Email).
		AssertProp("auth.user.id", user.ID).AssertPropMissing("user.password").AssertPropMissing("auth.user.remember_token")

	browser.From("/profile").Patch("/profile", nil).AssertInvalid("image")
	c.AssertDatabaseHas("users", db.Values{"id": user.ID, "image": nil, "name": user.Name})

	other := c.Create(factories.User)
	c.ActingAs(&other).Get("/signature").AssertOK().AssertProp("hash", nil).AssertPropMissing("signatureUrl")

	pictured := c.Create(factories.User, func(u *models.User) {
		u.Image = new("1.jpg")
	})
	c.ActingAs(&pictured).Get("/profile").AssertOK().AssertInertia("Picture").AssertProp("user.image", "1.jpg")
}
