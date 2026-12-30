package feature_test

import (
	"testing"

	"app/tests"
)

func TestHomeAndProtectedPages(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Home").
		AssertProp("auth.user", nil).
		AssertProp("status", nil).AssertProp("error", nil).AssertSee(`"encryptHistory":true`)
	for _, path := range []string{"/dashboard", "/events", "/signature", "/profile"} {
		client.Get(path).AssertRedirect("/auth/keycloak/redirect")
	}
	client.Patch("/profile", nil).AssertRedirect("/auth/keycloak/redirect")
	client.Post("/logout", nil).AssertRedirect("/auth/keycloak/redirect")
	client.WithHeader("Sec-Fetch-Site", "cross-site").Post("/missing", nil).AssertNotFound()
	client.Get("/missing").AssertNotFound().AssertInertia("Error")
}
