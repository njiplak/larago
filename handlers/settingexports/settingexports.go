package settingexports

import (
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
	"app/support/csvexport"
)

var columns = []csvexport.Column[models.Setting]{
	{Header: "ID", Value: func(s models.Setting) string { return csvexport.Int(s.ID) }},
	{Header: "Key", Value: func(s models.Setting) string { return s.Key }},
	{Header: "Type", Value: func(s models.Setting) string { return s.Type }},
	{Header: "Value", Value: func(s models.Setting) string { return csvexport.Optional(s.Value) }},
	{Header: "Public", Value: func(s models.Setting) string { return csvexport.Bool(s.Public) }},
	{Header: "Updated at", Value: func(s models.Setting) string { return csvexport.Time(s.UpdatedAt) }},
	{Header: "Deleted at", Value: func(s models.Setting) string { return csvexport.OptionalTime(s.DeletedAt) }},
}

// Show downloads the settings the list's filters and sort select, as a CSV.
func Show(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	rows, err := services.From(r).Settings.Rows(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return csvexport.Download("settings.csv", columns, rows)
}
