package twofactorresets

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

// Store clears a user's enrollment so they can sign in with their password alone and enroll again: the
// support path for someone who lost both their device and their recovery codes.
func Store(r *web.Request) *web.Response {
	svc := services.From(r)

	user, err := svc.Users.Find(r, r.PathValue("user"))
	if err != nil {
		return web.Fail(err)
	}

	if err := svc.TwoFactor.Reset(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Two-factor authentication was reset for "+user.Name+".")

	return web.RedirectRoute("setting.users.index")
}
