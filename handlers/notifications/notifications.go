package notifications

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

	notifications, err := services.From(r).Notifications.List(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("notifications/Index", inertia.Props{"notifications": notifications, "query": query})
}

// Update marks a notification read and opens the page it points to, if any.
func Update(r *web.Request) *web.Response {
	notification, err := services.From(r).Notifications.MarkRead(r, r.PathValue("notification"))
	if err != nil {
		return web.Fail(err)
	}

	if notification.URL != nil {
		return web.Redirect(*notification.URL)
	}

	return web.Back()
}
