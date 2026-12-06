package activityexports

import (
	"encoding/json"

	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
	"app/support/csvexport"
)

var columns = []csvexport.Column[models.Activity]{
	{Header: "ID", Value: func(a models.Activity) string { return csvexport.Int(a.ID) }},
	{Header: "When", Value: func(a models.Activity) string { return csvexport.Time(a.CreatedAt) }},
	{Header: "Event", Value: func(a models.Activity) string { return csvexport.Optional(a.Event) }},
	{Header: "Subject type", Value: func(a models.Activity) string { return csvexport.Optional(a.SubjectType) }},
	{Header: "Subject ID", Value: func(a models.Activity) string { return csvexport.Optional(a.SubjectID) }},
	{Header: "By", Value: causer},
	{Header: "Properties", Value: properties},
}

// Show downloads the activity the list's filters and sort select, as a CSV.
func Show(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	rows, err := services.From(r).Activities.Rows(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return csvexport.Download("activity.csv", columns, rows)
}

func causer(a models.Activity) string {
	if a.Causer == nil {
		return "System"
	}

	return a.Causer.Name
}

func properties(a models.Activity) string {
	encoded, err := json.Marshal(a.Properties.V)
	if err != nil {
		return ""
	}

	return string(encoded)
}
