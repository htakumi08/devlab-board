package dashboard

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := auth.User[models.User](r)
	store := config.From(r).Session.Driver
	if store == "database" {
		store = "postgres"
	}
	return web.JSON(map[string]any{
		"message": "authenticated api is available", "user": user,
		"cards": []map[string]string{
			{"label": "Session", "value": "active"},
			{"label": "Store", "value": store},
			{"label": "Role", "value": user.Role},
		},
	})
}

func UserAgent(r *web.Request) *web.Response {
	return web.JSON(map[string]string{"userAgent": r.UserAgent()})
}
