package settings

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
)

type SettingForm struct {
	Key   string  `json:"key"`
	Value *string `json:"value"`

	setting *models.Setting
}

func (f *SettingForm) Rules() validation.Rules {
	unique := model.Unique[models.Setting]()
	if f.setting != nil {
		unique = unique.Ignore(f.setting)
	}

	return validation.For(f,
		rule.Field(&f.Key, rule.Bail, rule.Required, rule.Max(255), rule.Func(notHeldByADeletedSetting), unique),
	)
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	settings, err := services.From(r).Settings.List(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/settings/Index", inertia.Props{"settings": settings, "query": query})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("setting/settings/Form")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SettingForm]()
	if err != nil {
		return web.Fail(err)
	}

	setting := models.Setting{Key: form.Key, Value: form.Value}
	if err := services.From(r).Settings.Create(r, &setting); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Setting created.")

	return web.RedirectRoute("setting.settings.index")
}

func Edit(r *web.Request) *web.Response {
	setting, err := services.From(r).Settings.Find(r, r.PathValue("setting"))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/settings/Form", inertia.Props{"setting": setting})
}

func Update(r *web.Request) *web.Response {
	settings := services.From(r).Settings

	setting, err := settings.Find(r, r.PathValue("setting"))
	if err != nil {
		return web.Fail(err)
	}

	form := SettingForm{setting: &setting}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := settings.Update(r, &setting, db.Values{"key": form.Key, "value": form.Value}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Setting updated.")

	return web.RedirectRoute("setting.settings.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := services.From(r).Settings.Delete(r, r.PathValue("setting")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Setting deleted.")

	return web.RedirectRoute("setting.settings.index")
}

func notHeldByADeletedSetting(ctx context.Context, field validation.Field) error {
	trashed, err := services.From(ctx).Settings.HasTrashedKey(ctx, field.String())
	if err != nil {
		return err
	}
	if trashed {
		return field.Fail("That key belongs to a deleted setting. Restore it, or use a different key.")
	}

	return nil
}
