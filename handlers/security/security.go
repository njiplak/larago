package security

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Security"})

	sessions := services.From(r).Sessions

	devices, err := sessions.ForUser(r, models.CurrentUser(r).ID, r.Session().ID())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("settings/Security", inertia.Props{
		"sessions":          devices,
		"sessionsAvailable": sessions.Available(r),
	})
}
