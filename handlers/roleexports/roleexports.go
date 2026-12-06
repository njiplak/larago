package roleexports

import (
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
	"app/support/csvexport"
)

var columns = []csvexport.Column[models.Role]{
	{Header: "ID", Value: func(r models.Role) string { return csvexport.Int(r.ID) }},
	{Header: "Name", Value: func(r models.Role) string { return r.Name }},
	{Header: "Permissions", Value: permissionNames},
	{Header: "Created at", Value: func(r models.Role) string { return csvexport.Time(r.CreatedAt) }},
}

// Show downloads the roles the list's filters and sort select, as a CSV.
func Show(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	rows, err := services.From(r).Roles.Rows(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return csvexport.Download("roles.csv", columns, rows)
}

func permissionNames(r models.Role) string {
	names := make([]string, len(r.Permissions))
	for i, permission := range r.Permissions {
		names[i] = permission.Name
	}

	return strings.Join(names, ", ")
}
