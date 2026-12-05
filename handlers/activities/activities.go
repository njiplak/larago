package activities

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/repositories"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	activities, err := services.From(r).Activities.List(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/activities/Index", inertia.Props{"activities": activities, "query": query})
}
