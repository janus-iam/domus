package routes

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, _ *config.Config) {
	route.Get("/health", health)
	route.Fallback(notFound)
}

func health(*web.Request) *web.Response {
	return web.JSON(map[string]string{"status": "ok", "framework": "laravel-go", "version": laravel.Version})
}

func notFound(*web.Request) *web.Response {
	return web.Abort(http.StatusNotFound)
}
