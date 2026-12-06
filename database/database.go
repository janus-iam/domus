// Package database shares Domus connection settings between Laravel and
// standalone commands. Only the application's migrate command owns the schema.
package database

import (
	"fmt"
	"path/filepath"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
)

var Drivers = []db.Driver{postgres.Driver, sqlite.Driver}

// Configure also accepts the postgres/sqlite DB_CONNECTION names used by Rust.
func Configure(cfg *config.Config, _ *config.Env) {
	conn := cfg.Database.Connection
	switch cfg.Database.Default {
	case "", "postgres":
		if conn.URL == "" {
			conn.URL = "postgres://postgres:password@127.0.0.1:5432/domus"
		}
	case "sqlite":
		if conn.URL == "" {
			conn.URL = "sqlite:storage/app/domus.sqlite"
		}
	default:
		return // Laravel reports unknown connection names.
	}
	cfg.Database.Connection = conn
	if name := cfg.Database.Default; name != "" {
		cfg.Database.Connections = map[string]config.Connection{name: conn}
	}
}

// Open gives a standalone process its own pool to the same database as the
// web application. Bind a message context with conn.Context(ctx) to use the
// same model.Query[models.User] and db.Transaction helpers as HTTP handlers.
func Open() (*db.DB, error) {
	root := config.Root()
	env := config.ReadEnv(root)
	cfg := config.FromEnv(env)
	Configure(cfg, env)
	if err := env.Err(); err != nil {
		return nil, err
	}
	conn := cfg.Database.Connection
	if name := cfg.Database.Default; name != "" {
		var ok bool
		if conn, ok = cfg.Database.Connections[name]; !ok {
			return nil, fmt.Errorf("unknown DB_CONNECTION %q", name)
		}
	}
	base := cfg.App.BasePath
	if !filepath.IsAbs(base) {
		base = filepath.Join(root, base)
	}
	return db.Open(db.Config{
		Name: cfg.Database.Default, URL: conn.URL, BasePath: base,
		WriteURL: conn.WriteURL, ReadHosts: conn.ReadHosts, Sticky: conn.Sticky,
		MaxConnections: conn.MaxConnections, MaxLifetime: conn.MaxLifetime,
		TimePrecision: conn.TimePrecision, Init: conn.Init,
	}, Drivers...)
}
