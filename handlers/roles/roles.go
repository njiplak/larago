package roles

import (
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

type RoleForm struct {
	Name        string  `json:"name"`
	Permissions []int64 `json:"permissions"`

	role *models.Role
}

func (f *RoleForm) Rules() validation.Rules {
	unique := model.Unique[models.Role]()
	if f.role != nil {
		unique = unique.Ignore(f.role)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), unique),
		rule.Field(&f.Permissions, rule.Max(100), rule.Each(model.Exists[models.Permission]())),
	)
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	roles, err := services.From(r).Roles.List(r, query)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/roles/Index", inertia.Props{"roles": roles, "query": query})
}

func Create(r *web.Request) *web.Response {
	permissions, err := services.From(r).Permissions.Grouped(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/roles/Form", inertia.Props{"permissions": permissions})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RoleForm]()
	if err != nil {
		return web.Fail(err)
	}

	role := models.Role{Name: form.Name}
	if err := services.From(r).Roles.CreateWithPermissions(r, &role, form.Permissions); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Role created.")

	return web.RedirectRoute("setting.roles.index")
}

func Edit(r *web.Request) *web.Response {
	svc := services.From(r)

	role, err := svc.Roles.Find(r, r.PathValue("role"))
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := svc.Permissions.Grouped(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/roles/Form", inertia.Props{"role": role, "permissions": permissions})
}

func Update(r *web.Request) *web.Response {
	roles := services.From(r).Roles

	role, err := roles.Find(r, r.PathValue("role"))
	if err != nil {
		return web.Fail(err)
	}

	form := RoleForm{role: &role}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := roles.UpdateWithPermissions(r, &role, db.Values{"name": form.Name}, form.Permissions); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Role updated.")

	return web.RedirectRoute("setting.roles.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := services.From(r).Roles.Delete(r, r.PathValue("role")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Role deleted.")

	return web.RedirectRoute("setting.roles.index")
}
