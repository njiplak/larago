package recoverycodes

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	twoFactor := services.From(r).TwoFactor
	if !twoFactor.Enabled(user) {
		return web.Abort(http.StatusNotFound)
	}

	if err := twoFactor.RegenerateRecoveryCodes(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "New recovery codes generated. The old ones no longer work.")

	return web.RedirectRoute("two-factor.show")
}
