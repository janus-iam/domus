package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDomusIdentity(ctx context.Context) error {
	// Skip when Domus identity columns already exist. Never recreate the
	// table (or lose existing users).
	present, err := schema.HasColumn(ctx, "users", "keycloak_id")
	if err != nil || present {
		return err
	}
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("password").Nullable().Change()
		table.Text("image").Nullable()
		table.String("plain_email").Nullable()
		table.String("hash").Nullable()
		table.String("keycloak_id").Nullable().Unique()
	})
}
