package bulksettingdeletions

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
)

type BulkDelete struct {
	IDs []int64 `json:"ids"`
}

func (f *BulkDelete) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDs, rule.Required, rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[BulkDelete]()
	if err != nil {
		return web.Fail(err)
	}

	deleted, err := services.From(r).Settings.DeleteMany(r, form.IDs)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("%d settings deleted.", deleted))

	return web.RedirectRoute("setting.settings.index")
}
