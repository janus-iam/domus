package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        *string    `json:"-"`
	RememberToken   *string    `json:"-"`
	Image           *string    `json:"image"`
	PlainEmail      *string    `json:"plain_email"`
	Hash            *string    `json:"hash"`
	KeycloakID      *string    `json:"keycloak_id"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// UserByKeycloakID uses the contextual connection (HTTP request or worker pool).
func UserByKeycloakID(ctx context.Context, subject string) (*User, error) {
	user, err := model.Query[User]().Where("keycloak_id", "=", subject).First(ctx)
	return auth.Found(&user, err)
}
