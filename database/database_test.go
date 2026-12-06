package database_test

import (
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/bootstrap"
	"app/database"
	"app/models"
)

func TestWorkerSeesCommittedAppUser(t *testing.T) {
	// Use a file: separate processes can't share an in-memory SQLite database.
	t.Setenv("DB_CONNECTION", "sqlite")
	t.Setenv("DATABASE_URL", "sqlite:"+filepath.Join(t.TempDir(), "domus.sqlite"))
	t.Setenv("DB_WRITE_URL", "")
	t.Setenv("DB_READ_HOSTS", "")
	opts := bootstrap.Options()
	client := laraveltest.New(t, opts)
	ctx := client.Context()
	m := db.Migrator{DB: db.From(ctx), Migrations: opts.Migrations}
	if _, err := m.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Ada", Email: "ada@example.test", KeycloakID: new("kc-42"), Hash: new("signature")}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}

	worker, err := database.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer worker.Close()
	got, err := model.Query[models.User]().Where("keycloak_id", "=", "kc-42").First(worker.Context(t.Context()))
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != user.ID || got.Hash == nil || *got.Hash != *user.Hash || got.Password != nil {
		t.Fatalf("worker didn't read the same Domus user: %+v", got)
	}
}
