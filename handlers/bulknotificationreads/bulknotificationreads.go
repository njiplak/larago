package bulknotificationreads

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Store(r *web.Request) *web.Response {
	if _, err := services.From(r).Notifications.MarkAllRead(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "All notifications marked as read.")

	return web.Back()
}
