package passwordconfirmations

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type ConfirmPassword struct {
	Password string `json:"password"`
}

func (f *ConfirmPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Confirm password"})

	return inertia.Render("auth/ConfirmPassword")
}

func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[ConfirmPassword](); err != nil {
		return web.Fail(err)
	}

	r.Session().Put("auth.password_confirmed_at", date.Now(r).Unix())

	return auth.RedirectIntendedRoute("dashboard")
}
