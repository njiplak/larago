package home

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Larago Starter Pack", TitleTemplate: "%s"})

	return inertia.Render("Home")
}
