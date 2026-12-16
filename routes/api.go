package routes

import (
	"github.com/crenspire/laravel-go-apitoken"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/present"
)

// API serves /api. Send an API token from the settings page in the Authorization: Bearer header.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(apitoken.Via[models.User]()).Group(func(route *routing.Router) {
		route.Get("/user", user).Middleware(apitoken.CheckAbilities{Abilities: []string{"read"}})
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

func user(r *web.Request) *web.Response {
	return web.JSON(present.NewUser(r.User[models.User]()))
}
