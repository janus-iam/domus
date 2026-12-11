package services

import (
	"context"
	"strings"

	"github.com/Nerzal/gocloak/v15"
)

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
