package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Log in"})

	return inertia.Render("auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		if err := svc.Activities.RecordFailedLogin(r, form.Email, r.IP()); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("email", "These credentials do not match our records.")
	}

	challenged, err := actions.LogIn(r, user, form.Remember)
	if err != nil {
		return web.Fail(err)
	}
	if challenged {
		return web.RedirectRoute("two-factor.login")
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := services.From(r).Activities.RecordAuth(r, "logout", models.CurrentUser(r), r.IP()); err != nil {
		return web.Fail(err)
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("home")
}
