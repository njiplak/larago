package accounts

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type DeleteAccount struct {
	Password string `json:"password"`
}

func (f *DeleteAccount) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteAccount](); err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)
	user := models.CurrentUser(r)

	if err := svc.Users.DeleteAccount(r, user); err != nil {
		return web.Fail(err)
	}

	if err := svc.Sessions.DeleteAll(r, user.ID); err != nil {
		return web.Fail(err)
	}

	if err := svc.Tokens.RevokeAll(r, user.ID); err != nil {
		return web.Fail(err)
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)
	inertia.Flash(r, "status", "Your account was deleted.")

	return web.RedirectRoute("home")
}
