package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Keycloak   *Keycloak
	ClickHouse ClickHouse
}

func New(env *config.Env, _ *laravel.App) Services {
	return Services{
		Keycloak: NewKeycloak(
			env.String("KEYCLOAK_ISSUER", "https://auth.getjanus.eu/realms/dev"),
			env.String("KEYCLOAK_CLIENT_ID", "domus-web"),
			env.String("KEYCLOAK_CLIENT_SECRET", ""),
			env.String("APP_URL", "http://localhost"),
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
