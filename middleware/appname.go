package middleware

import (
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/web"

	"app/services"
)

// AppName ends every page title with the app_name setting, so renaming the app in its settings renames
// it everywhere, with APP_NAME as the fallback.
type AppName struct{}

func (AppName) Handle(r *web.Request, next web.Next) *web.Response {
	name, err := services.From(r).Settings.Value(r, "app_name", config.From(r).App.Name)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{TitleTemplate: "%s · " + name})

	return next(r)
}
