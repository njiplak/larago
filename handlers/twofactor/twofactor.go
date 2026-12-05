package twofactor

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	twoFactor := services.From(r).TwoFactor

	props := inertia.Props{
		"enabled": twoFactor.Enabled(user),
		"pending": twoFactor.Pending(user),
	}

	if twoFactor.Pending(user) {
		qrCode, err := twoFactor.QRCodeSVG(r, user)
		if err != nil {
			return web.Fail(err)
		}

		props["qrCode"] = qrCode
		props["secretKey"] = twoFactor.SecretKey(user)
	}

	if twoFactor.Enabled(user) {
		props["recoveryCodes"] = twoFactor.RecoveryCodes(user)
	}

	head.Merge(r, head.Head{Title: "Two-factor authentication"})

	return inertia.Render("settings/TwoFactor", props)
}

func Store(r *web.Request) *web.Response {
	if err := services.From(r).TwoFactor.Enable(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("two-factor.show")
}

func Destroy(r *web.Request) *web.Response {
	if err := services.From(r).TwoFactor.Disable(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Two-factor authentication is off.")

	return web.RedirectRoute("two-factor.show")
}
