package userrestorations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Store(r *web.Request) *web.Response {
	if err := services.From(r).Users.Restore(r, r.PathValue("user")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "User restored.")

	return web.RedirectRoute("setting.users.index")
}
