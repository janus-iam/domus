package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestProfileAndSignature(t *testing.T) {
	c := tests.New(t)
	user := c.Create(factories.User, func(u *models.User) {
		u.Hash = new("abc123")
	})
	browser := c.ActingAs(&user)
	browser.Get("/signature").AssertOK().AssertInertia("Signature").AssertProp("hash", "abc123").
		AssertProp("signatureUrl", "https://signature.getjanus.eu/v1/abc123.svg")
	browser.Get("/profile").AssertOK().AssertInertia("Profile").AssertProp("user.email", user.Email).
		AssertProp("auth.user.id", user.ID).AssertPropMissing("user.password").AssertPropMissing("auth.user.remember_token")

	image := "https://cdn.getjanus.eu/avatar.png"
	browser.From("/profile").Patch("/profile", url.Values{"image": {image}, "name": {"not editable"}}).
		AssertRedirect("/profile").AssertSessionHas("status", "Profile picture updated")
	c.AssertDatabaseHas("users", db.Values{"id": user.ID, "image": image, "name": user.Name})
	for _, invalid := range []string{"not-a-valid-url", "https://example.test/" + strings.Repeat("x", 2048)} {
		browser.From("/profile").Patch("/profile", url.Values{"image": {invalid}}).AssertInvalid("image")
	}
	c.AssertDatabaseHas("users", db.Values{"id": user.ID, "image": image})
	// ActingAs supplies its model directly; the real session loads the latest
	// row on each request. Clear the image as a user who has one.
	updated, err := model.Find[models.User](c.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	c.ActingAs(&updated).From("/profile").Patch("/profile", url.Values{"image": {""}}).AssertRedirect("/profile").AssertValid()
	c.AssertDatabaseHas("users", db.Values{"id": user.ID, "image": nil})

	other := c.Create(factories.User)
	c.ActingAs(&other).Get("/signature").AssertOK().AssertProp("signatureUrl", nil).AssertProp("hash", nil)
}
