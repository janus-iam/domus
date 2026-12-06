package handlers

import (
	"log/slog"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Events(r *web.Request) *web.Response {
	query := struct {
		Limit uint32 `json:"limit"`
	}{Limit: 100}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	c := services.From(r).ClickHouse
	props := inertia.Props{"table": c.Table, "keycloakUserId": nil, "rows": []services.KeycloakEvent{}, "error": nil}
	if id := models.CurrentUser(r).KeycloakID; id != nil && *id != "" {
		props["keycloakUserId"] = *id
		rows, err := c.Events(r, *id, query.Limit)
		if err != nil {
			slog.ErrorContext(r, "Failed to query ClickHouse events", "error", err)
			props["error"] = "Unable to load events right now. Please try again later."
		} else {
			props["rows"] = rows
		}
	}
	return inertia.Render("Events", props)
}
