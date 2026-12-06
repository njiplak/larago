package permissions

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/modules"
	"app/repositories"
	"app/services"
)

type PermissionForm struct {
	Name string `json:"name"`

	permission *models.Permission
}

func (f *PermissionForm) Rules() validation.Rules {
	unique := model.Unique[models.Permission]()
	if f.permission != nil {
		unique = unique.Ignore(f.permission)
	}

	return validation.For(f,
		rule.Field(&f.Name,
			rule.Bail,
			rule.Required,
			rule.Max(255),
			rule.Regex(`^[a-z_]+\.[a-z_]+$`).Message("The name must follow the module.action format (e.g., campaign.create)."),
			unique,
		),
	)
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := services.From(r).Permissions.List(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/permissions/Index", inertia.Props{
		"permissions": permissions,
		"query":       query,
		"guarded":     modules.AllPermissions(),
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("setting/permissions/Form")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PermissionForm]()
	if err != nil {
		return web.Fail(err)
	}

	permission := models.Permission{Name: form.Name}
	if err := services.From(r).Permissions.Create(r, &permission); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Permission created.")

	return web.RedirectRoute("setting.permissions.index")
}

func Edit(r *web.Request) *web.Response {
	permission, err := services.From(r).Permissions.Find(r, r.PathValue("permission"))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/permissions/Form", inertia.Props{"permission": permission})
}

func Update(r *web.Request) *web.Response {
	permissions := services.From(r).Permissions

	permission, err := permissions.Find(r, r.PathValue("permission"))
	if err != nil {
		return web.Fail(err)
	}

	form := PermissionForm{permission: &permission}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := permissions.Update(r, &permission, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Permission updated.")

	return web.RedirectRoute("setting.permissions.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := services.From(r).Permissions.Delete(r, r.PathValue("permission")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Permission deleted.")

	return web.RedirectRoute("setting.permissions.index")
}
