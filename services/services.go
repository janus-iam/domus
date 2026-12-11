package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	KeycloakAuth  *KeycloakAuth
	KeycloakAdmin *KeycloakAdmin
	Pictures      *Pictures
	ClickHouse    ClickHouse
}

func New(env *config.Env, _ *laravel.App) Services {
	issuer := env.String("KEYCLOAK_ISSUER", "https://auth.getjanus.eu/realms/dev")
	return Services{
		KeycloakAuth: NewKeycloakAuth(
			issuer,
			env.String("KEYCLOAK_CLIENT_ID", "domus-web"),
			env.String("APP_URL", "http://localhost"),
		),
		KeycloakAdmin: NewKeycloakAdmin(
			issuer,
			env.String("KEYCLOAK_ADMIN_CLIENT_ID", ""),
			env.String("KEYCLOAK_ADMIN_CLIENT_SECRET", ""),
			env.String("KEYCLOAK_ADMIN_REALM", ""),
		),
		Pictures: NewPictures(
			env.String("JANUS_ENDPOINT", ""),
			env.String("JANUS_PICTURES_BUCKET_NAME", ""),
			env.String("JANUS_BUCKET_ACCESS_KEY_ID", ""),
			env.String("JANUS_BUCKET_SECRET_KEY", ""),
			env.String("JANUS_BUCKET_REGION", "eu-paris-1"),
		),
		ClickHouse: ClickHouse{
			URL:      env.String("CLICKHOUSE_URL", "https://events.getjanus.eu"),
			User:     env.String("CLICKHOUSE_USER", "default"),
			Password: env.String("CLICKHOUSE_PASSWORD", ""),
			Database: env.String("CLICKHOUSE_DATABASE", "keycloak_events"),
			Table:    env.String("CLICKHOUSE_EVENTS_TABLE", "events"),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
