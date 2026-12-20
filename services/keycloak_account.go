package services

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Only retain the fields used for decisions and comparisons. In particular,
// credentialData, secretData and arbitrary user attributes must stay out.
type accountUser struct {
	ID            string              `json:"id"`
	FirstName     *string             `json:"firstName"`
	LastName      *string             `json:"lastName"`
	Email         string              `json:"email"`
	EmailVerified *bool               `json:"emailVerified"`
	Attributes    map[string][]string `json:"attributes"`
}

func (u accountUser) plainEmail() string {
	if values := u.Attributes["plain_email"]; len(values) > 0 {
		return strings.TrimSpace(values[0])
	}
	return ""
}

func (k *KeycloakAdmin) PlainEmail(ctx context.Context, subject string) (string, bool) {
	user := k.account(ctx, subject, false).User
	return user.plainEmail(), user.ID == subject
}

type accountCredential struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Label   string `json:"userLabel"`
	Created int64  `json:"createdDate"`
}

type requiredAction struct {
	Alias      string `json:"alias"`
	ProviderID string `json:"providerId"`
	Enabled    bool   `json:"enabled"`
}

type accountSnapshot struct {
	User        accountUser
	Credentials []accountCredential
	Providers   []requiredAction
	CanDelete   bool
}

// A credential ID becomes a single kc_action parameter, never another action.
var credentialID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,255}$`)

func (c accountCredential) removable() bool {
	switch c.Type {
	case "otp", "recovery-authn-codes", "webauthn", "webauthn-passwordless":
		return credentialID.MatchString(c.ID)
	}
	return false
}

func (s accountSnapshot) enabled(action string) bool {
	return slices.ContainsFunc(s.Providers, func(p requiredAction) bool {
		return p.Enabled && p.Alias == action && p.ProviderID == action
	})
}

func (k *KeycloakAdmin) account(ctx context.Context, subject string, includeOptions bool) accountSnapshot {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if subject == "" || subject == "." || subject == ".." {
		return accountSnapshot{}
	}
	_, token, err := k.clientToken(ctx)
	if err != nil || token == nil || token.AccessToken == "" {
		return accountSnapshot{}
	}
	base := k.baseURL + "/admin/realms/" + url.PathEscape(k.realm)
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(path string, out any) bool {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+path, nil)
		if err != nil {
			return false
		}
		req.Header.Set("Authorization", "Bearer "+token.AccessToken)
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return false
		}
		const limit = 2 << 20
		body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
		return err == nil && len(body) <= limit && json.Unmarshal(body, out) == nil
	}

	var account accountSnapshot
	userPath := "/users/" + url.PathEscape(subject)
	if !get(userPath, &account.User) || account.User.ID != subject {
		return accountSnapshot{}
	}
	var credentials []accountCredential
	if get(userPath+"/credentials", &credentials) && !slices.ContainsFunc(credentials, func(c accountCredential) bool {
		return c.ID == "" || c.Type == ""
	}) {
		account.Credentials = credentials
	}
	if !includeOptions {
		return account
	}
	var providers []requiredAction
	if get("/authentication/required-actions", &providers) {
		account.Providers = providers
	}
	if account.enabled("delete_account") {
		var clients []struct {
			ID       string `json:"id"`
			ClientID string `json:"clientId"`
		}
		var roles []struct {
			Name string `json:"name"`
		}
		if get("/clients?clientId=account", &clients) && len(clients) == 1 && clients[0].ClientID == "account" &&
			clients[0].ID != "" && get(userPath+"/role-mappings/clients/"+url.PathEscape(clients[0].ID)+"/composite", &roles) {
			for _, role := range roles {
				if role.Name == "delete-account" {
					account.CanDelete = true
				}
			}
		}
	}
	return account
}
