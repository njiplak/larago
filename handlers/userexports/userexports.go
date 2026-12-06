package userexports

import (
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
	"app/support/csvexport"
)

var columns = []csvexport.Column[models.User]{
	{Header: "ID", Value: func(u models.User) string { return csvexport.Int(u.ID) }},
	{Header: "Name", Value: func(u models.User) string { return u.Name }},
	{Header: "Email", Value: func(u models.User) string { return u.Email }},
	{Header: "Roles", Value: roleNames},
	{Header: "Email verified at", Value: func(u models.User) string { return csvexport.OptionalTime(u.EmailVerifiedAt) }},
	{Header: "Created at", Value: func(u models.User) string { return csvexport.Time(u.CreatedAt) }},
	{Header: "Deleted at", Value: func(u models.User) string { return csvexport.OptionalTime(u.DeletedAt) }},
}

// Show downloads the users the list's filters and sort select, as a CSV.
func Show(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	rows, err := services.From(r).Users.Rows(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return csvexport.Download("users.csv", columns, rows)
}

func roleNames(u models.User) string {
	names := make([]string, len(u.Roles))
	for i, role := range u.Roles {
		names[i] = role.Name
	}

	return strings.Join(names, ", ")
}
