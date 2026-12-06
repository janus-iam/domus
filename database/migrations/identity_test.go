package migrations

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/schema"
)

func TestUpgradeExistingStarterDatabase(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx := conn.Context(t.Context())
	m := db.Migrator{DB: conn, Migrations: All[:3]}
	if _, err := m.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("users").Insert(ctx, db.Values{"name": "Existing", "email": "existing@example.test", "password": "stored-hash"}); err != nil {
		t.Fatal(err)
	}
	m.Migrations = All
	if _, err := m.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	hash, err := db.SelectOne[string](ctx, "select password from users where email = ?", "existing@example.test")
	if err != nil || hash != "stored-hash" {
		t.Fatalf("existing user's credential changed: %q, %v", hash, err)
	}
	for _, column := range []string{"email", "keycloak_id"} {
		if unique, err := schema.HasUnique(ctx, "users", column); err != nil || !unique {
			t.Fatalf("expected a unique %s: %v", column, err)
		}
	}
	if n, err := m.Migrate(ctx); err != nil || n != 0 {
		t.Fatalf("second migrate: ran %d, err %v", n, err)
	}
}
