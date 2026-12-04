package passwordresetlinks

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type ForgotPassword struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Forgot password"})

	return inertia.Render("auth/ForgotPassword")
}

func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[ForgotPassword](); err != nil {
		return web.Fail(err)
	}

	// Mock: the real handler calls auth.SendResetLink[models.User]...
	inertia.Flash(r, "status", "If that email has an account, we've sent it a reset link.")

	return web.Back()
}
