package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/me"
	"app/handlers/users"
	appmiddleware "app/middleware"
	"app/modules"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	// Every other API route needs a bearer token from /settings/api-tokens, and checks the same
	// permissions as the web routes, limited to the token's abilities.
	route.Middleware(
		auth.Via(appmiddleware.TokenUser),
		auth.Authenticate{},
		appmiddleware.TokenAbilities{},
		middleware.ThrottlePerMinute(60).WithBucket("api"),
	).Group(func(route *routing.Router) {
		route.Get("/user", me.Show).Name("api.user")
		route.Get("/users", users.Index).Name("api.users.index").Middleware(can(modules.Users, modules.View))
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
