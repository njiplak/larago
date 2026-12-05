package verificationlinks

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	head.Merge(r, head.Head{Title: "Verify email"})

	return inertia.Render("auth/VerifyEmail", inertia.Props{"email": user.Email})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "We've sent you a new verification link.")

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature), errors.Is(err, auth.ErrInvalidVerificationLink):
		inertia.Flash(r, "status", "That verification link has expired or is invalid. Please request a new one.")

		return web.RedirectRoute("verification.notice")
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Your email is verified.")

	return auth.RedirectIntendedRoute("dashboard")
}
