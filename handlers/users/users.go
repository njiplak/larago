package users

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/repositories"
	"app/services"
)

type UserForm struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Role     *int64 `json:"role"`

	user *models.User
}

func (f *UserForm) Rules() validation.Rules {
	unique := model.Unique[models.User]()
	if f.user != nil {
		unique = unique.Ignore(f.user)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Bail, rule.Required, rule.Email, rule.Max(255), rule.Func(notHeldByADeletedUser), unique),
		// A blank password on the edit form means "leave it alone", not "clear it"...
		rule.Field(&f.Password, rule.When(f.user == nil, rule.Required), rule.Password, hash.Password),
		rule.Field(&f.Role, model.Exists[models.Role]()),
	)
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[repositories.ListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)

	users, err := svc.Users.List(r, query)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(users)
	}

	roles, err := svc.Roles.Options(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/users/Index", inertia.Props{"users": users, "query": query, "roles": roles})
}

func Create(r *web.Request) *web.Response {
	roles, err := services.From(r).Roles.Options(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/users/Form", inertia.Props{"roles": roles})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UserForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := services.From(r).Users.CreateWithRoles(r, &user, roleIDs(form.Role)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "User created.")

	return web.RedirectRoute("setting.users.index")
}

func Edit(r *web.Request) *web.Response {
	svc := services.From(r)

	user, err := svc.Users.Find(r, r.PathValue("user"))
	if err != nil {
		return web.Fail(err)
	}

	roles, err := svc.Roles.Options(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setting/users/Form", inertia.Props{"user": user, "roles": roles})
}

func Update(r *web.Request) *web.Response {
	users := services.From(r).Users

	user, err := users.Find(r, r.PathValue("user"))
	if err != nil {
		return web.Fail(err)
	}

	form := UserForm{user: &user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": form.Name, "email": form.Email}
	if form.Email != user.Email {
		values["email_verified_at"] = nil
	}
	if form.Password != "" {
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		values["password"] = hashed
	}

	if err := users.UpdateWithRoles(r, &user, values, roleIDs(form.Role)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "User updated.")

	return web.RedirectRoute("setting.users.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := services.From(r).Users.Delete(r, r.PathValue("user")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "User deleted.")

	return web.RedirectRoute("setting.users.index")
}

func notHeldByADeletedUser(ctx context.Context, field validation.Field) error {
	trashed, err := services.From(ctx).Users.HasTrashedEmail(ctx, field.String())
	if err != nil {
		return err
	}
	if trashed {
		return field.Fail("That email belongs to a deleted user. Restore that user, or use a different email.")
	}

	return nil
}

func roleIDs(role *int64) []int64 {
	if role == nil {
		return []int64{}
	}

	return []int64{*role}
}
