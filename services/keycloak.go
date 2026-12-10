package services

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Nerzal/gocloak/v15"
	"github.com/coreos/go-oidc/v3/oidc"
	"go.laravel.com/web"
	"golang.org/x/oauth2"
)

const (
	CallbackPath = "/auth/keycloak/callback"
	challengeKey = "auth.keycloak.challenge"
	LogoutKey    = "auth.keycloak.logout"
)

type Keycloak struct {
	issuer, clientID, appURL                   string
	adminClientID, adminSecret, baseURL, realm string
	adminRealm                                 string
	httpClient                                 *http.Client
	mu                                         sync.Mutex
	provider                                   *oidc.Provider
}

type challenge struct {
	State, Nonce, Verifier string
	Expires                time.Time
}

type KeycloakProfile struct {
	Subject, Name                  string
	Email, PlainEmail, Image, Hash *string
	EmailVerified                  bool
}

var (
	errInvalidState = errors.New("Missing or invalid OAuth state. Please try signing in again.")
	errMissingCode  = errors.New("Missing authorization code in Keycloak callback.")
	errDenied       = errors.New("Keycloak sign-in was cancelled or denied.")
	errSignIn       = errors.New("Keycloak sign-in failed. Please try again.")
	errUnavailable  = errors.New("Keycloak sign-in is unavailable.")
)

func NewKeycloak(issuer, clientID, appURL, adminClientID, adminSecret, adminRealm string) *Keycloak {
	trimmedIssuer := strings.TrimRight(issuer, "/")
	baseURL, realm := trimmedIssuer, ""
	if index := strings.LastIndex(trimmedIssuer, "/realms/"); index >= 0 {
		baseURL = trimmedIssuer[:index]
		realm = strings.TrimPrefix(trimmedIssuer[index+len("/realms/"):], "/")
	}
	return &Keycloak{
		issuer:        trimmedIssuer,
		clientID:      clientID,
		appURL:        strings.TrimRight(appURL, "/"),
		adminClientID: adminClientID,
		adminSecret:   adminSecret,
		baseURL:       baseURL,
		realm:         realm,
		adminRealm:    strings.TrimSpace(adminRealm),
		httpClient:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (k *Keycloak) UpdatePicture(ctx context.Context, subject, picture string) error {
	if k.adminClientID == "" || k.adminSecret == "" || k.realm == "" {
		return errUnavailable
	}
	adminRealm := k.adminRealm
	if adminRealm == "" {
		adminRealm = k.realm
	}
	client := gocloak.NewClient(k.baseURL)
	token, err := client.GetToken(ctx, adminRealm, gocloak.TokenOptions{
		ClientID: k.adminClientID, ClientSecret: k.adminSecret, GrantType: "client_credentials",
	})
	if err != nil {
		return err
	}
	user, err := client.GetUserByID(ctx, token.AccessToken, k.realm, subject)
	if err != nil {
		return err
	}
	if user.Attributes == nil {
		user.Attributes = make(map[string][]string)
	}
	user.Attributes["picture"] = []string{picture}
	return client.UpdateUser(ctx, token.AccessToken, k.realm, *user)
}

func (k *Keycloak) discover(ctx context.Context) (*oidc.Provider, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.provider == nil {
		if k.issuer == "" || k.clientID == "" || k.appURL == "" {
			return nil, errUnavailable
		}
		p, err := oidc.NewProvider(oidc.ClientContext(ctx, k.httpClient), k.issuer)
		if err != nil {
			return nil, err
		}
		k.provider = p
	}
	return k.provider, nil
}

func (k *Keycloak) oauth(p *oidc.Provider) oauth2.Config {
	ep := p.Endpoint()
	ep.AuthStyle = oauth2.AuthStyleInParams // public client; PKCE, no client_secret
	return oauth2.Config{
		ClientID: k.clientID, Endpoint: ep,
		RedirectURL: k.appURL + CallbackPath,
		Scopes: []string{
			oidc.ScopeOpenID, "profile", "email", "address",
			"microprofile-jwt", "phone", "picture", "plain_email",
		},
	}
}

func (k *Keycloak) AuthorizeURL(r *web.Request) (string, error) {
	ctx := oidc.ClientContext(r.Context(), k.httpClient)
	p, err := k.discover(ctx)
	if err != nil {
		return "", errUnavailable
	}
	c := challenge{
		State: rand.Text(), Nonce: rand.Text(), Verifier: oauth2.GenerateVerifier(),
		Expires: time.Now().Add(10 * time.Minute),
	}
	r.Session().Put(challengeKey, c)
	cfg := k.oauth(p)
	return cfg.AuthCodeURL(c.State, oidc.Nonce(c.Nonce), oauth2.S256ChallengeOption(c.Verifier)), nil
}

// Callback only returns messages suitable for display. In particular, never
// flash a token response body, a provider's error_description or its claims.
func (k *Keycloak) Callback(r *web.Request) (KeycloakProfile, string, error) {
	c, ok := r.Session().Pull[challenge](challengeKey)
	q := r.URL.Query()
	// Prefer the IdP's cancelled/denied signal when the browser still returned
	// our state, so the flash message matches what the user just did.
	if ok && time.Now().Before(c.Expires) && subtle.ConstantTimeCompare([]byte(c.State), []byte(q.Get("state"))) == 1 && q.Get("error") != "" {
		return KeycloakProfile{}, "", errDenied
	}
	if !ok || !time.Now().Before(c.Expires) || subtle.ConstantTimeCompare([]byte(c.State), []byte(q.Get("state"))) != 1 {
		return KeycloakProfile{}, "", errInvalidState
	}
	if q.Get("code") == "" {
		return KeycloakProfile{}, "", errMissingCode
	}
	ctx := oidc.ClientContext(r.Context(), k.httpClient)
	p, err := k.discover(ctx)
	if err != nil {
		return KeycloakProfile{}, "", errUnavailable
	}
	cfg := k.oauth(p)
	token, err := cfg.Exchange(ctx, q.Get("code"), oauth2.VerifierOption(c.Verifier))
	if err != nil {
		return KeycloakProfile{}, "", errSignIn
	}
	rawID, _ := token.Extra("id_token").(string)
	id, err := p.Verifier(&oidc.Config{ClientID: k.clientID}).Verify(ctx, rawID)
	if err != nil || id.Subject == "" || id.Nonce != c.Nonce ||
		(id.AccessTokenHash != "" && id.VerifyAccessToken(token.AccessToken) != nil) {
		return KeycloakProfile{}, "", errSignIn
	}
	var claims struct {
		oidcClaims
		AuthorizedParty string `json:"azp"`
	}
	if err := id.Claims(&claims); err != nil ||
		(claims.AuthorizedParty != "" && claims.AuthorizedParty != k.clientID) ||
		(len(id.Audience) > 1 && claims.AuthorizedParty == "") {
		return KeycloakProfile{}, "", errSignIn
	}
	if p.UserInfoEndpoint() != "" {
		info, err := p.UserInfo(ctx, oauth2.StaticTokenSource(token))
		if err != nil || info.Subject != id.Subject {
			return KeycloakProfile{}, "", errSignIn
		}
		// If UserInfo changes the email, an ID token's verification flag for
		// the old address cannot authorize linking the new one.
		if info.Email != "" && !strings.EqualFold(info.Email, claims.Email) {
			claims.EmailVerified = false
		}
		if err := info.Claims(&claims.oidcClaims); err != nil {
			return KeycloakProfile{}, "", errSignIn
		}
	}
	profile := claims.profile()
	if profile.Subject == "" {
		return KeycloakProfile{}, "", errSignIn
	}
	return profile, k.logoutURL(p, rawID), nil
}

type oidcClaims struct {
	Subject           string  `json:"sub"`
	Username          string  `json:"username"`
	PreferredUsername string  `json:"preferred_username"`
	Name              string  `json:"name"`
	Email             string  `json:"email"`
	EmailVerified     bool    `json:"email_verified"`
	Picture           *string `json:"picture"`
	Hash              *string `json:"hash"`
	PlainEmail        *string `json:"plain_email"`
}

func (c oidcClaims) profile() KeycloakProfile {
	claim := func(values ...string) *string {
		for _, raw := range values {
			if value := strings.TrimSpace(raw); value != "" {
				return &value
			}
		}
		return nil
	}
	name := "Janus User"
	if value := claim(c.Username, c.PreferredUsername, c.Name, c.Email, ptr(c.PlainEmail)); value != nil {
		name = *value
	}
	email := claim(c.Email, ptr(c.PlainEmail))
	return KeycloakProfile{
		Subject: strings.TrimSpace(c.Subject), Name: name, Email: email,
		EmailVerified: c.EmailVerified, PlainEmail: trimPtr(c.PlainEmail),
		Image: trimPtr(c.Picture), Hash: trimPtr(c.Hash),
	}
}

func (k *Keycloak) logoutURL(p *oidc.Provider, idToken string) string {
	var metadata struct {
		EndSession string `json:"end_session_endpoint"`
	}
	if p.Claims(&metadata) != nil || metadata.EndSession == "" {
		return ""
	}
	u, err := url.Parse(metadata.EndSession)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	q := u.Query()
	q.Set("client_id", k.clientID)
	q.Set("id_token_hint", idToken)
	q.Set("post_logout_redirect_uri", k.appURL+"/")
	u.RawQuery = q.Encode()
	return u.String()
}

func ptr(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func trimPtr(v *string) *string {
	if v == nil {
		return nil
	}
	if value := strings.TrimSpace(*v); value != "" {
		return &value
	}
	return nil
}
