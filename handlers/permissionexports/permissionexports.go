package permissionexports

import (
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
	"app/support/csvexport"
)

var columns = []csvexport.Column[models.Permission]{
	{Header: "ID", Value: func(p models.Permission) string { return csvexport.Int(p.ID) }},
	{Header: "Name", Value: func(p models.Permission) string { return p.Name }},
	{Header: "Created at", Value: func(p models.Permission) string { return csvexport.Time(p.CreatedAt) }},
}

// Show downloads the permissions the list's filters and sort select, as a CSV.
func Show(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	rows, err := services.From(r).Permissions.Rows(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return csvexport.Download("permissions.csv", columns, rows)
}
