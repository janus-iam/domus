package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestHomeAndProtectedPages(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Home").
		AssertProp("health.version", laravel.Version).AssertProp("health.status", "connected").
		AssertProp("health.framework", "Laravel Go").AssertProp("auth.user", nil).
		AssertProp("status", nil).AssertProp("error", nil).AssertSee(`"encryptHistory":true`)
	for _, path := range []string{"/dashboard", "/events", "/signature", "/profile"} {
		client.Get(path).AssertRedirect("/")
	}
	client.Patch("/profile", nil).AssertRedirect("/")
	client.Post("/logout", nil).AssertRedirect("/")
	client.WithHeader("Sec-Fetch-Site", "cross-site").Post("/missing", nil).AssertNotFound()
	client.Get("/missing").AssertNotFound().AssertInertia("Error")
}
