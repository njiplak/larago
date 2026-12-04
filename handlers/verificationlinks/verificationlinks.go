package verificationlinks

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Verify email"})

	return inertia.Render("auth/VerifyEmail", inertia.Props{"email": models.CurrentUser(r).Email})
}

func Store(r *web.Request) *web.Response {
	// Mock: the real handler calls auth.SendVerificationLink...
	inertia.Flash(r, "status", "We've sent you a new verification link.")

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	// Mock: the real handler calls auth.VerifyEmail[models.User], which checks the signed link...
	inertia.Flash(r, "status", "Mock: your email is verified.")

	return web.RedirectRoute("dashboard")
}
