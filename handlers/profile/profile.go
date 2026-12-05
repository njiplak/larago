package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(models.CurrentUser(r))),
	), nil
}

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Profile settings"})

	return inertia.Render("settings/Profile")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	emailChanged := form.Email != user.Email

	values := db.Values{"name": form.Name, "email": form.Email}
	if emailChanged {
		values["email_verified_at"] = nil
	}

	if err := services.From(r).Users.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	if emailChanged {
		if err := auth.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Profile saved.")

	return web.Back()
}
