package feature_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"
	"golang.org/x/oauth2"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type oidcServer struct {
	issuer, challenge, nonce string
	redirectURI              string
	userInfo                 map[string]any
	tokenStatus              int
	tokenBody                string
	server                   *httptest.Server
}

func startOIDC(t *testing.T, userInfo map[string]any) *oidcServer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithHeader("kid", "k"))
	if err != nil {
		t.Fatal(err)
	}
	s := &oidcServer{userInfo: userInfo, tokenStatus: http.StatusOK, redirectURI: "https://domus.test/auth/keycloak/callback"}
	mux := http.NewServeMux()
	send := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(v); err != nil {
			t.Error(err)
		}
	}
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		send(w, map[string]any{
			"issuer": s.issuer, "authorization_endpoint": s.issuer + "/auth",
			"token_endpoint": s.issuer + "/token", "jwks_uri": s.issuer + "/keys",
			"userinfo_endpoint": s.issuer + "/me", "end_session_endpoint": s.issuer + "/end",
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, _ *http.Request) {
		send(w, jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "k", Algorithm: "RS256", Use: "sig"}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if s.tokenStatus != http.StatusOK {
			http.Error(w, s.tokenBody, s.tokenStatus)
			return
		}
		if r.FormValue("client_id") != "domus-web" || r.FormValue("code") != "auth-code" ||
			r.FormValue("redirect_uri") != s.redirectURI ||
			oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != s.challenge ||
			r.FormValue("client_secret") != "" {
			http.Error(w, "invalid PKCE exchange", http.StatusBadRequest)
			return
		}
		claims, _ := json.Marshal(map[string]any{
			"iss": s.issuer, "sub": s.userInfo["sub"], "aud": "domus-web",
			"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(), "nonce": s.nonce,
		})
		sig, err := signer.Sign(claims)
		if err != nil {
			t.Error(err)
			return
		}
		raw, _ := sig.CompactSerialize()
		send(w, map[string]any{
			"id_token": raw, "access_token": "access-token", "refresh_token": "refresh-token",
			"token_type": "Bearer", "expires_in": 300,
		})
	})
	mux.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer access-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		send(w, s.userInfo)
	})
	s.server = httptest.NewServer(mux)
	t.Cleanup(s.server.Close)
	s.issuer = s.server.URL
	return s
}

func (s *oidcServer) client(t *testing.T) *laraveltest.Client {
	t.Helper()
	return tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL": "https://domus.test", "KEYCLOAK_ISSUER": s.issuer,
		"KEYCLOAK_CLIENT_ID": "domus-web",
	}))
}

func (s *oidcServer) startLogin(t *testing.T, c *laraveltest.Client) string {
	t.Helper()
	path, _ := s.startAuth(t, c, "/auth/keycloak/redirect")
	return path
}

func (s *oidcServer) startAuth(t *testing.T, c *laraveltest.Client, entry string) (string, url.Values) {
	t.Helper()
	res := c.Get(entry).AssertStatus(http.StatusFound)
	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	q := location.Query()
	s.challenge, s.nonce = q.Get("code_challenge"), q.Get("nonce")
	if location.Scheme+"://"+location.Host+location.Path != s.issuer+"/auth" {
		t.Fatalf("authorize URL %q", location)
	}
	if q.Get("client_id") != "domus-web" || q.Get("response_type") != "code" ||
		q.Get("code_challenge_method") != "S256" || s.challenge == "" || s.nonce == "" || q.Get("state") == "" ||
		q.Get("redirect_uri") != "https://domus.test/auth/keycloak/callback" {
		t.Fatalf("unexpected authorization request: %v", q)
	}
	for _, scope := range []string{"openid", "email", "profile", "address", "microprofile-jwt", "phone", "picture", "plain_email"} {
		if !slices.Contains(strings.Fields(q.Get("scope")), scope) {
			t.Errorf("missing scope %s", scope)
		}
	}
	return "/auth/keycloak/callback?code=auth-code&state=" + url.QueryEscape(q.Get("state")), q
}

func TestKeycloakRegistration(t *testing.T) {
	s := startOIDC(t, map[string]any{"sub": "kc-new", "username": "newcomer", "email": "new@example.test"})
	c := s.client(t)
	path, q := s.startAuth(t, c, "/auth/keycloak/register")
	if q.Get("prompt") != "create" {
		t.Fatalf("registration prompt %q", q.Get("prompt"))
	}
	c.Get(path).AssertRedirect("/dashboard").AssertAuthenticated()
	c.AssertDatabaseHas("users", db.Values{"name": "newcomer", "keycloak_id": "kc-new"})
}

func TestKeycloakPKCELoginAndLogout(t *testing.T) {
	s := startOIDC(t, map[string]any{
		"sub": "kc-alice", "username": " alice ", "email": "alice@example.test", "email_verified": true,
		"picture": "https://cdn.example.test/alice.png", "plain_email": "alias@example.test", "hash": "abc123",
	})
	c := s.client(t)
	c.Get("/signature").AssertRedirect("/auth/keycloak/redirect")
	path := s.startLogin(t, c)
	c.Get(path).AssertRedirect("/signature").AssertAuthenticated().AssertCookieMissing("remember_web")
	c.AssertDatabaseHas("users", db.Values{
		"name": "alice", "email": "alice@example.test", "keycloak_id": "kc-alice",
		"plain_email": "alias@example.test", "hash": "abc123", "image": "https://cdn.example.test/alice.png",
	})
	c.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertProp("message", "This is private").
		AssertProp("user.keycloak_id", "kc-alice").AssertProp("auth.user.name", "alice").AssertPropMissing("user.remember_token")
	end := c.WithoutRedirects().Post("/logout", nil).
		AssertStatus(http.StatusFound).AssertGuest().AssertCookieMissing("remember_web")
	u, err := url.Parse(end.Header.Get("Location"))
	if err != nil || u.Path != "/end" || u.Query().Get("post_logout_redirect_uri") != "https://domus.test/" ||
		u.Query().Get("id_token_hint") == "" || u.Query().Get("client_id") != "domus-web" {
		t.Fatal("missing provider logout redirect", u, err)
	}
	c.Get("/dashboard").AssertRedirect("/auth/keycloak/redirect")
}

func TestCallbackConsumesStateAndRejectsBadRequests(t *testing.T) {
	for _, tc := range []struct{ name, query, message string }{
		{"wrong state", "code=bad&state=wrong", "Missing or invalid OAuth state. Please try signing in again."},
		{"missing code", "state=STATE", "Missing authorization code in Keycloak callback."},
		{"denied", "error=denied&error_description=private&state=STATE", "Keycloak sign-in was cancelled or denied."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := startOIDC(t, map[string]any{"sub": "unused"})
			c := s.client(t)
			path := s.startLogin(t, c)
			state, err := url.Parse(path)
			if err != nil {
				t.Fatal(err)
			}
			c.Get("/auth/keycloak/callback?"+strings.ReplaceAll(tc.query, "STATE", url.QueryEscape(state.Query().Get("state")))).
				AssertRedirect("/").AssertGuest().AssertProp("error", tc.message)
			c.Get(path).AssertRedirect("/").AssertGuest()
		})
	}
}

func TestKeycloakHidesProviderFailure(t *testing.T) {
	s := startOIDC(t, map[string]any{"sub": "unused"})
	s.tokenStatus, s.tokenBody = http.StatusInternalServerError, "private provider details"
	c := s.client(t)
	path := s.startLogin(t, c)
	c.Get(path).AssertRedirect("/").AssertGuest().
		AssertProp("error", "Keycloak sign-in failed. Please try again.").AssertDontSee("private provider details")
}

func TestKeycloakNonceMismatch(t *testing.T) {
	s := startOIDC(t, map[string]any{"sub": "kc", "email": "a@example.test"})
	c := s.client(t)
	path := s.startLogin(t, c)
	s.nonce = "mismatch"
	c.Get(path).AssertRedirect("/").AssertGuest().AssertProp("error", "Keycloak sign-in failed. Please try again.")
}

func TestKeycloakExternalInertiaVisit(t *testing.T) {
	s := startOIDC(t, map[string]any{"sub": "unused"})
	c := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL": "https://portal.example.test", "KEYCLOAK_ISSUER": s.issuer, "KEYCLOAK_CLIENT_ID": "domus-web",
	}))
	version, _ := vite.From(c.Context()).ManifestHash()
	r := c.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version).Get("/auth/keycloak/redirect").
		AssertStatus(http.StatusConflict).AssertHeaderMissing("Location")
	u, err := url.Parse(r.Header.Get("X-Inertia-Location"))
	if err != nil || u.Host != strings.TrimPrefix(s.issuer, "http://") ||
		u.Query().Get("redirect_uri") != "https://portal.example.test/auth/keycloak/callback" {
		t.Fatal("external Inertia visit lost the provider location or configured callback", u, err)
	}
}

func TestSubjectAndEmailClaimFallbacks(t *testing.T) {
	for _, tc := range []struct {
		name, email, display string
		claims               map[string]any
	}{
		{"plain email", "alias@example.test", "alias@example.test", map[string]any{"sub": "s1", "email": " ", "plain_email": "alias@example.test"}},
		{"no email", "s1@keycloak.local", "Janus User", map[string]any{"sub": "s1"}},
		{"missing subject", "", "", map[string]any{"sub": " ", "name": "unknown"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := startOIDC(t, tc.claims)
			c := s.client(t)
			cb := c.Get(s.startLogin(t, c))
			if tc.email == "" {
				cb.AssertRedirect("/").AssertGuest().AssertProp("error", "Keycloak sign-in failed. Please try again.")
				c.AssertDatabaseEmpty("users")
			} else {
				cb.AssertRedirect("/dashboard").AssertAuthenticated().AssertProp("user.name", tc.display).AssertProp("user.email", tc.email)
			}
		})
	}
}

func TestKeycloakEmailLinking(t *testing.T) {
	for _, tc := range []struct {
		name                              string
		verified, alreadyLinked, succeeds bool
	}{
		{"unverified email", false, false, false},
		{"different subject already linked", true, true, false},
		{"verified email links local account", true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := startOIDC(t, nil)
			c := s.client(t)
			user := c.Create(factories.User, func(u *models.User) {
				u.EmailVerifiedAt = nil
				u.Image = new("https://cdn.example.test/keep.png")
				if tc.alreadyLinked {
					u.KeycloakID = new("existing-sub")
				}
			})
			s.userInfo = map[string]any{"sub": "new-sub", "name": "Display Name", "email": user.Email, "email_verified": tc.verified}
			cb := c.Get(s.startLogin(t, c))
			c.AssertDatabaseCount("users", 1)
			if tc.succeeds {
				cb.AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
				c.AssertDatabaseHas("users", db.Values{"id": user.ID, "keycloak_id": "new-sub", "name": "Display Name", "image": *user.Image})
				c.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
			} else {
				cb.AssertRedirect("/").AssertGuest().AssertProp("error", "Unable to link this account. Verify your email address in Keycloak and try again.")
				c.AssertDatabaseHas("users", db.Values{"id": user.ID, "keycloak_id": user.KeycloakID, "name": user.Name})
			}
		})
	}
}

func TestReturningSubjectKeepsIdentity(t *testing.T) {
	s := startOIDC(t, nil)
	c := s.client(t)
	user := c.Create(factories.User, func(u *models.User) {
		u.KeycloakID, u.PlainEmail = new("existing-sub"), new("original@example.test")
	})
	other := c.Create(factories.User)
	s.userInfo = map[string]any{"sub": "existing-sub", "preferred_username": "new name", "email": other.Email, "hash": "newhash"}
	c.Get(s.startLogin(t, c)).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	c.AssertDatabaseCount("users", 2).AssertDatabaseHas("users", db.Values{
		"id": user.ID, "email": user.Email, "name": "new name", "hash": "newhash", "plain_email": *user.PlainEmail,
	})
}
