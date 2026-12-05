package twofactorconfirmations

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Confirmation struct {
	Code string `json:"code"`
}

func (f *Confirmation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Confirmation]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	twoFactor := services.From(r).TwoFactor
	if !twoFactor.Pending(user) {
		return web.Abort(http.StatusNotFound)
	}

	confirmed, err := twoFactor.Confirm(r, user, form.Code)
	if err != nil {
		return web.Fail(err)
	}
	if !confirmed {
		return web.Invalid("code", "The provided code was invalid.")
	}

	inertia.Flash(r, "status", "Two-factor authentication is on. Store your recovery codes somewhere safe.")

	return web.RedirectRoute("two-factor.show")
}
