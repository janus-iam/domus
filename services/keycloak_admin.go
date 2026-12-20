package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/Nerzal/gocloak/v15"
)

var ErrKeycloakSessionNotFound = errors.New("Keycloak session not found")

// KeycloakAdmin manages users through the Admin REST API with a confidential
// service account, separate from the public client KeycloakAuth signs in with.
type KeycloakAdmin struct {
	baseURL, realm         string
	clientID, clientSecret string
	tokenRealm             string
}

// NewKeycloakAdmin manages users in the issuer's realm. The service account
// authenticates in tokenRealm, which defaults to that same realm.
func NewKeycloakAdmin(issuer, clientID, clientSecret, tokenRealm string) *KeycloakAdmin {
	baseURL, realm := strings.TrimRight(issuer, "/"), ""
	if index := strings.LastIndex(baseURL, "/realms/"); index >= 0 {
		baseURL, realm = baseURL[:index], strings.TrimPrefix(baseURL[index+len("/realms/"):], "/")
	}
	tokenRealm = strings.TrimSpace(tokenRealm)
	if tokenRealm == "" {
		tokenRealm = realm
	}
	return &KeycloakAdmin{
		baseURL: baseURL, realm: realm,
		clientID: clientID, clientSecret: clientSecret,
		tokenRealm: tokenRealm,
	}
}

func (k *KeycloakAdmin) UpdatePicture(ctx context.Context, subject, picture string) error {
	if k.clientID == "" || k.clientSecret == "" || k.realm == "" {
		return errUnavailable
	}
	client := gocloak.NewClient(k.baseURL)
	token, err := client.GetToken(ctx, k.tokenRealm, gocloak.TokenOptions{
		ClientID: k.clientID, ClientSecret: k.clientSecret, GrantType: "client_credentials",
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

func (k *KeycloakAdmin) UserSessions(ctx context.Context, subject string) ([]json.RawMessage, error) {
	_, token, err := k.clientToken(ctx)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(k.baseURL, "/") + "/admin/realms/" + url.PathEscape(k.realm) + "/users/" + url.PathEscape(subject) + "/sessions"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create Keycloak sessions request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+token.AccessToken)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("get Keycloak sessions for user %q: %w", subject, err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("get Keycloak sessions for user %q: HTTP %d", subject, response.StatusCode)
	}
	var sessions []json.RawMessage
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&sessions); err != nil {
		return nil, fmt.Errorf("decode Keycloak sessions for user %q: %w", subject, err)
	}
	return sessions, nil
}

func (k *KeycloakAdmin) RevokeUserSession(ctx context.Context, subject, sessionID string) error {
	sessions, err := k.UserSessions(ctx, subject)
	if err != nil {
		return err
	}
	owned := false
	for _, session := range sessions {
		var summary struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(session, &summary); err != nil {
			return fmt.Errorf("decode Keycloak session: %w", err)
		}
		if summary.ID == sessionID {
			owned = true
			break
		}
	}
	if !owned {
		return ErrKeycloakSessionNotFound
	}
	client, token, err := k.clientToken(ctx)
	if err != nil {
		return err
	}
	if err := client.LogoutUserSession(ctx, token.AccessToken, k.realm, sessionID); err != nil {
		return fmt.Errorf("revoke Keycloak session: %w", err)
	}
	return nil
}

func (k *KeycloakAdmin) clientToken(ctx context.Context) (*gocloak.GoCloak, *gocloak.JWT, error) {
	if k.clientID == "" || k.clientSecret == "" || k.realm == "" {
		return nil, nil, errUnavailable
	}
	client := gocloak.NewClient(k.baseURL)
	token, err := client.GetToken(ctx, k.tokenRealm, gocloak.TokenOptions{
		ClientID: k.clientID, ClientSecret: k.clientSecret, GrantType: "client_credentials",
	})
	if err != nil {
		return nil, nil, fmt.Errorf("get Keycloak admin token: %w", err)
	}
	return client, token, nil
}

func (k *KeycloakAdmin) UpdatePlainEmail(ctx context.Context, subject, email string) error {
	if k.clientID == "" || k.clientSecret == "" || k.realm == "" {
		return errUnavailable
	}
	client := gocloak.NewClient(k.baseURL)
	token, err := client.GetToken(ctx, k.tokenRealm, gocloak.TokenOptions{
		ClientID: k.clientID, ClientSecret: k.clientSecret, GrantType: "client_credentials",
	})
	if err != nil {
		return fmt.Errorf("get Keycloak admin token: %w", err)
	}
	user, err := client.GetUserByID(ctx, token.AccessToken, k.realm, subject)
	if err != nil {
		return fmt.Errorf("get Keycloak user %q: %w", subject, err)
	}
	if user.ID == nil || *user.ID != subject {
		return fmt.Errorf("Keycloak user %q did not match the signed-in subject", subject)
	}
	if user.Attributes == nil {
		user.Attributes = make(map[string][]string)
	}
	user.Attributes["plain_email"] = []string{email}
	if err := client.UpdateUser(ctx, token.AccessToken, k.realm, *user); err != nil {
		return fmt.Errorf("update Keycloak user %q: %w", subject, err)
	}
	return nil
}

func (k *KeycloakAdmin) ProxyCreatedUserEmail(ctx context.Context, subject, hashSecret, proxyDomain string) error {
	if k.clientID == "" || k.clientSecret == "" || k.realm == "" {
		return errUnavailable
	}
	client := gocloak.NewClient(k.baseURL)
	token, err := client.GetToken(ctx, k.tokenRealm, gocloak.TokenOptions{
		ClientID: k.clientID, ClientSecret: k.clientSecret, GrantType: "client_credentials",
	})
	if err != nil {
		return fmt.Errorf("get Keycloak admin token: %w", err)
	}
	user, err := client.GetUserByID(ctx, token.AccessToken, k.realm, subject)
	if err != nil {
		return fmt.Errorf("get Keycloak user %q: %w", subject, err)
	}
	if user.Attributes == nil {
		user.Attributes = make(map[string][]string)
	}

	plainEmail := ""
	if values := user.Attributes["plain_email"]; len(values) > 0 {
		plainEmail = strings.TrimSpace(values[0])
	}
	changed := false
	if plainEmail == "" {
		if user.Email == nil || strings.TrimSpace(*user.Email) == "" {
			return fmt.Errorf("Keycloak user %q has no email to proxy", subject)
		}
		plainEmail = strings.TrimSpace(*user.Email)
		user.Attributes["plain_email"] = []string{plainEmail}
		digest := keycloakUserDigest(hashSecret, subject)
		proxyEmail := digest + "@" + proxyDomain
		user.Email = &proxyEmail
		user.Attributes["hash"] = []string{digest}
		changed = true
	} else if values := user.Attributes["hash"]; len(values) == 0 || values[0] == "" {
		user.Attributes["hash"] = []string{keycloakUserDigest(hashSecret, subject)}
		changed = true
	}
	if !changed {
		return nil
	}
	if err := client.UpdateUser(ctx, token.AccessToken, k.realm, *user); err != nil {
		return fmt.Errorf("update Keycloak user %q: %w", subject, err)
	}
	return nil
}

func keycloakUserDigest(secret, subject string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(subject))
	return hex.EncodeToString(mac.Sum(nil))
}
