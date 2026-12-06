package middleware

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Inertia() inertia.Middleware {
	return inertia.Middleware{
		EncryptHistory: true,
		ErrorPage:      "Error",
		Share: func(r *web.Request) (inertia.Props, error) {
			return inertia.Props{
				"name":   config.From(r).App.Name,
				"auth":   inertia.Props{"user": models.CurrentUser(r)},
				"status": r.Session().Get("status"),
				"error":  r.Session().Get("error"),
			}, nil
		},
	}
}
