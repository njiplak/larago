package settingrestorations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Store(r *web.Request) *web.Response {
	if err := services.From(r).Settings.Restore(r, r.PathValue("setting")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Setting restored.")

	return web.RedirectRoute("setting.settings.index")
}
