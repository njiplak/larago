package dashboard

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/modules"
	"app/policies"
	"app/repositories"
	"app/services"
)

const recentActivityLimit = 8

type Stat struct {
	Title string `json:"title"`
	Value int    `json:"value"`
	Href  string `json:"href"`
}

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Dashboard"})

	access, err := policies.AccessOf(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	stats, err := statsFor(r, access)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{"stats": stats}
	if access.Can(modules.Activities.Permission(modules.View)) {
		if props["activities"], err = services.From(r).Activities.Recent(r, recentActivityLimit); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Dashboard", props)
}

// statsFor counts the modules access may view, each linking to its list.
func statsFor(ctx context.Context, access repositories.Access) ([]Stat, error) {
	svc := services.From(ctx)
	counters := []struct {
		module modules.Module
		title  string
		count  func() (int, error)
	}{
		{modules.Users, "Active users", func() (int, error) { return svc.Users.Count(ctx) }},
		{modules.Roles, "Roles", func() (int, error) { return svc.Roles.Count(ctx) }},
		{modules.Activities, "Changes in the last 7 days", func() (int, error) {
			return svc.Activities.CountSince(ctx, date.Now(ctx).AddDate(0, 0, -7))
		}},
	}

	stats := []Stat{}
	for _, counter := range counters {
		if !access.Can(counter.module.Permission(modules.View)) {
			continue
		}

		value, err := counter.count()
		if err != nil {
			return nil, err
		}

		stats = append(stats, Stat{Title: counter.title, Value: value, Href: counter.module.Nav.Href})
	}

	return stats, nil
}
