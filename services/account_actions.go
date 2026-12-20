package services

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"go.laravel.com/web"
	"golang.org/x/oauth2"
)

const (
	ActionCallbackPath = "/account/actions/callback"
	ActionSessionKey   = "account.keycloak.pending"
)

var (
	ErrInvalidAction  = errors.New("Invalid account action or missing confirmation.")
	ErrCredential     = errors.New("Credential not found.")
	ErrDisabledAction = errors.New("This action is unavailable. Check the current options and try again.")
)

// Keycloak 26.8.3: enabled required actions don't necessarily implement
// initiatedActionSupport. Janus further limits profile edits to names.
var accountActions = []string{
	"UPDATE_PASSWORD", "CONFIGURE_TOTP", "CONFIGURE_RECOVERY_AUTHN_CODES",
	"webauthn-register", "webauthn-register-passwordless", "delete_credential",
	"UPDATE_PROFILE", "VERIFY_PROFILE", "UPDATE_EMAIL", "VERIFY_EMAIL",
	"update_user_locale", "TERMS_AND_CONDITIONS", "delete_account",
}

var credentialTypes = map[string]string{
	"UPDATE_PASSWORD":                "password",
	"CONFIGURE_TOTP":                 "otp",
	"CONFIGURE_RECOVERY_AUTHN_CODES": "recovery-authn-codes",
	"webauthn-register":              "webauthn",
	"webauthn-register-passwordless": "webauthn-passwordless",
}

type CredentialOption struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Label string `json:"label"`
}

func (k *KeycloakAdmin) AccountOptions(ctx context.Context, subject string) (map[string]string, []CredentialOption, string, map[string]string) {
	s := k.account(ctx, subject, true)
	reasons := make(map[string]string)
	for _, id := range accountActions {
		reasons[id] = s.disabledReason(id)
	}
	options := []CredentialOption{}
	if reasons["delete_credential"] == "" {
		for _, c := range s.Credentials {
			if c.removable() {
				options = append(options, CredentialOption{c.ID, c.Type, c.Label})
			}
		}
	}
	return reasons, options, s.User.plainEmail(), s.signInStatus()
}

func (s accountSnapshot) signInStatus() map[string]string {
	if s.Credentials == nil {
		return map[string]string{}
	}
	counts := map[string]int{}
	for _, c := range s.Credentials {
		counts[c.Type]++
	}
	return map[string]string{
		"UPDATE_PASSWORD":                countStatus(counts["password"], "No password is set.", "A password is already set.", "passwords are already set."),
		"CONFIGURE_TOTP":                 countStatus(counts["otp"], "No authenticator app is set up.", "An authenticator app is already set up.", "authenticator apps are already set up."),
		"CONFIGURE_RECOVERY_AUTHN_CODES": countStatus(counts["recovery-authn-codes"], "No recovery codes are generated.", "Recovery codes are already generated.", "sets of recovery codes are already generated."),
		"webauthn-register":              countStatus(counts["webauthn"], "No security key is registered.", "A security key is already registered.", "security keys are already registered."),
		"webauthn-register-passwordless": countStatus(counts["webauthn-passwordless"], "No passkey is registered.", "A passkey is already registered.", "passkeys are already registered."),
	}
}

func countStatus(n int, none, one, many string) string {
	switch n {
	case 0:
		return none
	case 1:
		return one
	default:
		return fmt.Sprintf("%d %s", n, many)
	}
}

func (s accountSnapshot) disabledReason(id string) string {
	switch id {
	case "UPDATE_EMAIL":
		if s.User.ID == "" {
			return "Domus could not check availability with Keycloak."
		}
		return ""
	case "update_user_locale":
		return "Janus supports English only. Keycloak cannot start this action from an app."
	case "VERIFY_PROFILE", "TERMS_AND_CONDITIONS":
		return "Keycloak can request this at sign-in, but apps cannot start it."
	}
	switch {
	case s.User.ID == "" || s.Providers == nil:
		return "Domus could not check availability with Keycloak."
	case !s.enabled(id):
		return "This action is not enabled in Keycloak."
	case (credentialTypes[id] != "" || id == "delete_credential") && s.Credentials == nil:
		return "Domus could not read your credentials."
	case id == "delete_credential" && !slices.ContainsFunc(s.Credentials, accountCredential.removable):
		return "You have no removable credentials."
	case id == "delete_account" && !s.CanDelete:
		return "Domus could not confirm permission to delete your account."
	case id == "VERIFY_EMAIL" && (s.User.Email == "" || s.User.EmailVerified == nil):
		return "No email address is available for verification."
	case id == "VERIFY_EMAIL" && *s.User.EmailVerified:
		return "Your email is already verified."
	}
	return ""
}

type AccountAction struct {
	Action       string `json:"action"`
	CredentialID string `json:"credentialId"`
	SkipIfExists bool   `json:"skipIfExists"`
	Confirmed    bool   `json:"confirmed"`
	Answer       string `json:"answer"`
}

type PendingAction struct {
	Challenge   challenge
	Request     AccountAction
	Before      accountUser
	Credentials map[string]int64
}

func (s accountSnapshot) pending(c challenge, req AccountAction) PendingAction {
	p := PendingAction{Challenge: c, Request: req, Before: accountUser{ID: s.User.ID}}
	switch req.Action {
	case "UPDATE_PROFILE":
		p.Before.FirstName, p.Before.LastName = s.User.FirstName, s.User.LastName
	case "VERIFY_EMAIL":
		p.Before.Email = s.User.Email
	default:
		if kind := credentialTypes[req.Action]; kind != "" {
			p.Credentials = make(map[string]int64)
			for _, credential := range s.Credentials {
				if credential.Type == kind {
					p.Credentials[credential.ID] = credential.Created
				}
			}
		}
	}
	return p
}

func (k *KeycloakAuth) actionConfig(p *oidc.Provider) oauth2.Config {
	cfg := k.oauth(p)
	cfg.RedirectURL = k.appURL + ActionCallbackPath
	cfg.Scopes = []string{oidc.ScopeOpenID}
	return cfg
}

func (s *Services) StartAccountAction(ctx context.Context, subject string, req AccountAction) (string, PendingAction, error) {
	action := req.Action
	if !slices.Contains(accountActions, action) || action == "UPDATE_EMAIL" ||
		(req.SkipIfExists && action != "webauthn-register" && action != "webauthn-register-passwordless") ||
		(action != "delete_credential" && req.CredentialID != "") ||
		(action == "delete_credential" && !credentialID.MatchString(req.CredentialID)) ||
		((action == "delete_credential" || action == "delete_account") && !req.Confirmed) ||
		(action == "delete_account" && strings.TrimSpace(req.Answer) != "12") {
		return "", PendingAction{}, ErrInvalidAction
	}
	before := s.KeycloakAdmin.account(ctx, subject, true)
	if action == "delete_credential" && before.Credentials != nil && !slices.ContainsFunc(before.Credentials, func(c accountCredential) bool {
		return c.removable() && c.ID == req.CredentialID
	}) {
		return "", PendingAction{}, ErrCredential
	}
	if before.disabledReason(action) != "" {
		return "", PendingAction{}, ErrDisabledAction
	}
	if req.SkipIfExists {
		action += ":skip_if_exists"
	} else if action == "delete_credential" {
		action += ":" + req.CredentialID
	}
	k := s.KeycloakAuth
	p, err := k.discover(ctx)
	if err != nil {
		return "", PendingAction{}, ErrDisabledAction
	}
	c := newChallenge(ctx)
	cfg := k.actionConfig(p)
	location := cfg.AuthCodeURL(c.State, oidc.Nonce(c.Nonce), oauth2.S256ChallengeOption(c.Verifier), oauth2.SetAuthURLParam("kc_action", action))
	return location, before.pending(c, req), nil
}

const (
	unverified = "Domus could not verify the result. Check your account in Keycloak."
	unchanged  = "Domus found no change to this setting in Keycloak."
)

func (s *Services) FinishAccountAction(r *web.Request, subject string) string {
	pending, ok := r.Session().Pull[PendingAction](ActionSessionKey)
	q, err := r.Query[struct {
		State  string `json:"state"`
		Code   string `json:"code"`
		Error  string `json:"error"`
		Action string `json:"kc_action"`
		Status string `json:"kc_action_status"`
	}]()
	if !ok || err != nil || !pending.Challenge.valid(r, q.State) {
		return "This action request is missing or expired. Start again from Account & security."
	}
	// A successful account deletion ends on Keycloak's own page. Domus
	// signs out before sending the user there, even if they later cancel.
	if subject != pending.Before.ID && !(subject == "" && pending.Request.Action == "delete_account") {
		return unverified
	}
	if q.Error == "access_denied" || q.Status == "cancelled" {
		return "The Keycloak action was cancelled or denied."
	}
	if q.Error != "" || (q.Action != "" && q.Action != pending.Request.Action) {
		return unverified
	}
	if q.Code == "" || q.Status == "" {
		return "Keycloak returned an incomplete response. No change was confirmed."
	}
	if q.Status != "success" {
		return unverified
	}
	k := s.KeycloakAuth
	ctx := oidc.ClientContext(r.Context(), k.httpClient)
	p, err := k.discover(ctx)
	if err != nil {
		return unverified
	}
	_, id, err := k.exchange(ctx, p, k.actionConfig(p), pending.Challenge, q.Code)
	if err != nil || id.Subject != pending.Before.ID {
		return unverified
	}
	return pending.compare(s.KeycloakAdmin.account(r, id.Subject, false))
}

func (p PendingAction) compare(after accountSnapshot) string {
	if after.User.ID == "" {
		return unverified
	}
	switch p.Request.Action {
	case "delete_account":
		return "The account still exists in Keycloak."
	case "UPDATE_PROFILE":
		if (after.User.FirstName != nil && ptr(p.Before.FirstName) != *after.User.FirstName) ||
			(after.User.LastName != nil && ptr(p.Before.LastName) != *after.User.LastName) {
			return "Your name changed in Keycloak."
		}
		if (p.Before.FirstName != nil && after.User.FirstName == nil) ||
			(p.Before.LastName != nil && after.User.LastName == nil) {
			return unverified
		}
		return unchanged
	case "VERIFY_EMAIL":
		if p.Before.Email != after.User.Email || after.User.EmailVerified == nil {
			return unverified
		}
		if *after.User.EmailVerified {
			return "Your email is now verified in Keycloak."
		}
		return unchanged
	}
	if after.Credentials == nil {
		return unverified
	}
	if p.Request.Action == "delete_credential" {
		for _, c := range after.Credentials {
			if c.ID == p.Request.CredentialID {
				return unchanged
			}
		}
		return "Keycloak no longer lists the selected credential."
	}
	kind := credentialTypes[p.Request.Action]
	for _, c := range after.Credentials {
		if c.Type != kind {
			continue
		}
		created, exists := p.Credentials[c.ID]
		if !exists {
			return "Keycloak now lists a new credential of the requested type."
		}
		if kind == "password" {
			if created <= 0 || c.Created <= 0 {
				return unverified
			}
			if c.Created > created {
				return "Keycloak reports a newer password."
			}
		}
	}
	if p.Request.SkipIfExists && len(p.Credentials) > 0 {
		return "A credential of this type already existed. No new registration was confirmed."
	}
	return unchanged
}
