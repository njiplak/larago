package profile

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Profile settings"})

	return inertia.Render("settings/Profile")
}

func Update(r *web.Request) *web.Response {
	if _, err := r.Validate[UpdateProfile](); err != nil {
		return web.Fail(err)
	}

	// Mock: the real update saves the user, clearing email_verified_at and calling auth.SendVerificationLink when the email changes...
	inertia.Flash(r, "status", "Mock: profile saved.")

	return web.Back()
}
