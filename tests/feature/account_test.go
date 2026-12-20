package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/services"
	"app/tests"
)

type accountFixture struct {
	*oidcServer
	client      *laraveltest.Client
	user        map[string]any
	credentials []map[string]any
	disabled    string
	deleteRole  bool
}

func newAccount(t *testing.T) *accountFixture {
	t.Helper()
	s := startOIDC(t, map[string]any{"sub": "alice"})
	c := s.client(t)
	c.Get(s.startLogin(t, c)).AssertAuthenticated()
	s.redirectURI = "https://domus.test/account/actions/callback"
	f := &accountFixture{
		oidcServer: s, client: c, deleteRole: true,
		user: map[string]any{"id": "alice", "firstName": "Alice", "email": "proxy@example.test", "emailVerified": false, "attributes": map[string]any{"plain_email": []string{"alice@example.test"}, "private": []string{"sensitive"}}},
		credentials: []map[string]any{
			{"id": "password-id", "type": "password", "createdDate": 100, "secretData": "sensitive"},
			{"id": "key-1", "type": "webauthn", "userLabel": "Laptop", "credentialData": "sensitive"},
		},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		send := json.NewEncoder(w).Encode
		if r.URL.Path == "/realms/master/protocol/openid-connect/token" && r.Method == http.MethodPost {
			send(map[string]string{"access_token": "admin-token", "token_type": "Bearer"})
			return
		}
		if r.Header.Get("Authorization") != "Bearer admin-token" {
			t.Errorf("unexpected Admin API request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(403)
			return
		}
		if r.Method == http.MethodPut && r.URL.RequestURI() == "/admin/realms/dev/users/alice" {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				w.WriteHeader(400)
				return
			}
			if email, ok := body["email"].(string); ok && email != f.user["email"] {
				t.Errorf("proxy email changed to %v", email)
			}
			f.user["attributes"] = body["attributes"]
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet {
			t.Errorf("unexpected Admin API request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(403)
			return
		}
		switch r.URL.RequestURI() {
		case "/admin/realms/dev/users/alice":
			send(f.user)
		case "/admin/realms/dev/users/alice/credentials":
			send(f.credentials)
		case "/admin/realms/dev/authentication/required-actions":
			var providers []map[string]any
			for _, id := range []string{"UPDATE_PASSWORD", "CONFIGURE_TOTP", "CONFIGURE_RECOVERY_AUTHN_CODES", "webauthn-register", "webauthn-register-passwordless", "delete_credential", "UPDATE_PROFILE", "VERIFY_PROFILE", "UPDATE_EMAIL", "VERIFY_EMAIL", "update_user_locale", "TERMS_AND_CONDITIONS", "delete_account"} {
				providers = append(providers, map[string]any{"alias": id, "providerId": id, "enabled": id != f.disabled})
			}
			send(providers)
		case "/admin/realms/dev/clients?clientId=account":
			send([]map[string]string{{"id": "account-uuid", "clientId": "account"}})
		case "/admin/realms/dev/users/alice/role-mappings/clients/account-uuid/composite":
			if f.deleteRole {
				send([]map[string]string{{"name": "delete-account"}})
			} else {
				send([]string{})
			}
		default:
			t.Errorf("unexpected Admin API path %s", r.URL)
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(server.Close)
	services.From(c.Context()).KeycloakAdmin = services.NewKeycloakAdmin(server.URL+"/realms/dev", "admin", "fixture-secret", "master")
	return f
}

func (f *accountFixture) start(t *testing.T, action string) string {
	t.Helper()
	id, param, _ := strings.Cut(action, ":")
	form := url.Values{"action": {id}}
	switch id {
	case "delete_credential":
		form.Set("credentialId", param)
		form.Set("confirmed", "true")
	case "delete_account":
		form.Set("confirmed", "true")
		form.Set("answer", "12")
	default:
		form.Set("skipIfExists", "false")
		if param == "skip_if_exists" {
			form.Set("skipIfExists", "true")
		}
	}
	response := f.client.Post("/account/actions", form).AssertStatus(http.StatusFound)
	location, err := url.Parse(response.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	q := location.Query()
	f.challenge, f.nonce = q.Get("code_challenge"), q.Get("nonce")
	if location.Scheme+"://"+location.Host+location.Path != f.issuer+"/auth" || q.Get("kc_action") != action ||
		q.Get("client_id") != "domus-web" || q.Get("scope") != "openid" || q.Get("response_type") != "code" ||
		q.Get("code_challenge_method") != "S256" || f.challenge == "" || f.nonce == "" || q.Get("state") == "" ||
		q.Get("redirect_uri") != f.redirectURI || q.Has("client_secret") || q.Has("code_verifier") {
		t.Fatalf("unexpected action authorization request: %v", q)
	}
	return "/account/actions/callback?state=" + url.QueryEscape(q.Get("state"))
}

const (
	actionSuccess    = "&code=auth-code&kc_action_status=success"
	unverifiedAction = "Domus could not verify the result. Check your account in Keycloak."
	unchangedAction  = "Domus found no change to this setting in Keycloak."
	expiredAction    = "This action request is missing or expired. Start again from Account & security."
)

func TestAccountAccess(t *testing.T) {
	c := tests.New(t)
	c.WithoutRedirects().Get("/account").AssertRedirect("/auth/keycloak/redirect")
	c.WithoutRedirects().Post("/account/actions", nil).AssertRedirect("/auth/keycloak/redirect")
	c.WithoutRedirects().Post("/account/email", nil).AssertRedirect("/auth/keycloak/redirect")
	c.Get("/account/actions/callback?code=sensitive").AssertRedirect("/").AssertGuest().AssertDontSee("sensitive")
	user := c.Create(factories.User)
	c.ActingAs(&user).Get("/account").AssertForbidden()
	c.ActingAs(&user).Post("/account/actions", nil).AssertForbidden()
	c.ActingAs(&user).Post("/account/email", url.Values{"email": {"alice@example.test"}}).AssertForbidden()
}

func TestAccountOptionsAndGuardrails(t *testing.T) {
	f := newAccount(t)
	c := f.client
	f.disabled = "CONFIGURE_TOTP"
	f.deleteRole = false
	c.Get("/account").AssertOK().AssertInertia("Account").
		AssertProp("disabledReasons.CONFIGURE_TOTP", "This action is not enabled in Keycloak.").
		AssertProp("disabledReasons.UPDATE_PROFILE", "").
		AssertProp("disabledReasons.UPDATE_EMAIL", "").
		AssertProp("plainEmail", "alice@example.test").
		AssertProp("signInStatus.UPDATE_PASSWORD", "A password is already set.").
		AssertProp("signInStatus.webauthn-register", "A security key is already registered.").
		AssertProp("signInStatus.webauthn-register-passwordless", "No passkey is registered.").
		AssertProp("signInStatus.CONFIGURE_TOTP", "No authenticator app is set up.").
		AssertProp("disabledReasons.delete_account", "Domus could not confirm permission to delete your account.").
		AssertProp("credentials.0.id", "key-1").AssertPropMissing("credentials.1").
		AssertDontSee("password-id").AssertDontSee("sensitive").AssertDontSee("admin-token").AssertDontSee("fixture-secret")
	for _, action := range []string{"CONFIGURE_TOTP", "VERIFY_PROFILE", "TERMS_AND_CONDITIONS", "update_user_locale", "delete_account"} {
		form := url.Values{"action": {action}, "confirmed": {"true"}}
		if action == "delete_account" {
			form.Set("answer", "12")
		}
		c.Post("/account/actions", form).AssertRedirect("/account").AssertProp("error", services.ErrDisabledAction.Error())
	}
	for _, form := range []url.Values{
		{"action": {"unknown"}}, {"action": {"UPDATE_EMAIL"}}, {"action": {"webauthn-register:skip_if_exists"}},
		{"action": {"UPDATE_PROFILE"}, "skipIfExists": {"true"}},
		{"action": {"UPDATE_PASSWORD"}, "credentialId": {"key-1"}},
		{"action": {"delete_account"}},
		{"action": {"delete_account"}, "confirmed": {"true"}},
		{"action": {"delete_account"}, "confirmed": {"true"}, "answer": {"11"}},
		{"action": {"delete_credential"}, "credentialId": {"key-1"}},
		{"action": {"delete_credential"}, "confirmed": {"true"}, "credentialId": {"key-1:extra"}},
	} {
		c.Post("/account/actions", form).AssertStatus(422)
	}
	for _, id := range []string{"someone-elses-key", "password-id"} {
		c.Post("/account/actions", url.Values{"action": {"delete_credential"}, "credentialId": {id}, "confirmed": {"true"}}).AssertNotFound()
	}
	f.credentials = append(f.credentials, map[string]any{"id": "passkey", "type": "webauthn-passwordless", "userLabel": "Phone"})
	c.Get("/account").AssertProp("signInStatus.webauthn-register-passwordless", "A passkey is already registered.")
	f.credentials = nil
	c.Get("/account").AssertProp("disabledReasons.UPDATE_PASSWORD", "Domus could not read your credentials.").
		AssertPropMissing("signInStatus.webauthn-register-passwordless")
	f.user["id"] = "different"
	c.Get("/account").AssertProp("disabledReasons.UPDATE_PROFILE", "Domus could not check availability with Keycloak.")
}

func TestAccountActionRequiresMatchingEvidence(t *testing.T) {
	for _, tc := range []struct {
		action string
		change func(*accountFixture)
		want   string
	}{
		{"UPDATE_PASSWORD", func(f *accountFixture) { f.credentials[0]["createdDate"] = 101 }, "Keycloak reports a newer password."},
		{"UPDATE_PASSWORD", func(f *accountFixture) { delete(f.credentials[0], "createdDate") }, unverifiedAction},
		{"CONFIGURE_TOTP", func(f *accountFixture) {
			f.credentials = append(f.credentials, map[string]any{"id": "otp-2", "type": "otp"})
		}, "Keycloak now lists a new credential of the requested type."},
		{"CONFIGURE_RECOVERY_AUTHN_CODES", func(f *accountFixture) {
			f.credentials = append(f.credentials, map[string]any{"id": "codes", "type": "recovery-authn-codes"})
		}, "Keycloak now lists a new credential of the requested type."},
		{"webauthn-register:skip_if_exists", func(f *accountFixture) {}, "A credential of this type already existed. No new registration was confirmed."},
		{"webauthn-register-passwordless:skip_if_exists", func(f *accountFixture) {
			f.credentials = append(f.credentials, map[string]any{"id": "passkey", "type": "webauthn-passwordless"})
		}, "Keycloak now lists a new credential of the requested type."},
		{"webauthn-register", func(f *accountFixture) {
			f.credentials = append(f.credentials, map[string]any{"id": "otp-2", "type": "otp"})
		}, unchangedAction},
		{"delete_credential:key-1", func(f *accountFixture) { f.credentials = f.credentials[:1] }, "Keycloak no longer lists the selected credential."},
		{"delete_credential:key-1", func(f *accountFixture) { f.credentials = nil }, unverifiedAction},
		{"UPDATE_PROFILE", func(f *accountFixture) { f.user["lastName"] = "Martin" }, "Your name changed in Keycloak."},
		{"UPDATE_PROFILE", func(f *accountFixture) { f.user["email"] = "other@example.test" }, unchangedAction},
		{"UPDATE_PROFILE", func(f *accountFixture) { delete(f.user, "firstName") }, unverifiedAction},
		{"UPDATE_PROFILE", func(f *accountFixture) { f.user = nil }, unverifiedAction},
		{"VERIFY_EMAIL", func(f *accountFixture) { f.user["emailVerified"] = true }, "Your email is now verified in Keycloak."},
		{"VERIFY_EMAIL", func(f *accountFixture) { f.user["emailVerified"] = true; f.user["email"] = "other@example.test" }, unverifiedAction},
	} {
		t.Run(tc.action, func(t *testing.T) {
			f := newAccount(t)
			callback := f.start(t, tc.action)
			tc.change(f)
			f.client.Get(callback+actionSuccess).AssertRedirect("/account").AssertAuthenticated().
				AssertFlash("accountNotice", tc.want).AssertDontSee("access-token").AssertDontSee("sensitive")
		})
	}
}

func TestAccountCallbackIsBoundAndSingleUse(t *testing.T) {
	f := newAccount(t)
	for _, tc := range []struct{ query, want string }{
		{"&code=auth-code", "Keycloak returned an incomplete response. No change was confirmed."},
		{"&kc_action_status=success", "Keycloak returned an incomplete response. No change was confirmed."},
		{"&error=access_denied&error_description=sensitive", "The Keycloak action was cancelled or denied."},
		{"&code=auth-code&kc_action_status=cancelled", "The Keycloak action was cancelled or denied."},
		{"&code=auth-code&kc_action_status=error", unverifiedAction},
		{actionSuccess + "&kc_action=UPDATE_PROFILE", unverifiedAction},
		{"&code=wrong&kc_action_status=success", unverifiedAction},
		{actionSuccess, unchangedAction},
	} {
		callback := f.start(t, "UPDATE_PASSWORD")
		f.client.Get(callback+tc.query).AssertFlash("accountNotice", tc.want).AssertDontSee("sensitive")
		f.client.Get(callback+actionSuccess).AssertFlash("accountNotice", expiredAction)
	}
	callback := f.start(t, "UPDATE_PROFILE")
	f.user["firstName"] = "Changed"
	f.client.Get(callback+"wrong"+actionSuccess).AssertFlash("accountNotice", expiredAction)
	callback = f.start(t, "UPDATE_PROFILE")
	f.nonce = "bad-nonce"
	f.client.Get(callback+actionSuccess).AssertFlash("accountNotice", unverifiedAction)
	callback = f.start(t, "UPDATE_PROFILE")
	f.userInfo["sub"] = "other"
	f.client.Get(callback+actionSuccess).AssertFlash("accountNotice", unverifiedAction).AssertProp("auth.user.keycloak_id", "alice")
	callback = f.start(t, "UPDATE_PROFILE")
	f.client.Travel(11 * time.Minute)
	f.client.Get(callback+actionSuccess).AssertFlash("accountNotice", expiredAction)
}

func TestAccountEmailUpdatesPlainEmail(t *testing.T) {
	f := newAccount(t)
	f.client.From("/account").Post("/account/email", url.Values{"email": {"not-an-email"}}).AssertRedirect("/account").AssertInvalid("email")
	f.client.From("/account").Post("/account/email", url.Values{"email": {"  new@example.test  "}}).
		AssertRedirect("/account").AssertFlash("accountNotice", "Your email address was updated.")
	f.client.Get("/account").AssertProp("plainEmail", "new@example.test")
	if f.user["email"] != "proxy@example.test" {
		t.Fatalf("proxy email %v", f.user["email"])
	}
	f.client.AssertDatabaseHas("users", db.Values{"keycloak_id": "alice", "plain_email": "new@example.test"})
}

func TestAccountDeletionEndsLocalSessionBeforeHandoff(t *testing.T) {
	f := newAccount(t)
	callback := f.start(t, "delete_account")
	f.client.Get(callback+"&kc_action_status=cancelled").AssertRedirect("/").AssertGuest().AssertProp("error", "The Keycloak action was cancelled or denied.")
	f.client.WithoutRedirects().Get("/dashboard").AssertRedirect("/auth/keycloak/redirect")
}
