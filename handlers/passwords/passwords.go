package passwords

import (
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		// Mock: add auth.CurrentPassword once this route sits behind auth.Authenticate, since it fails for guests...
		rule.Field(&f.CurrentPassword, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Update(r *web.Request) *web.Response {
	if _, err := r.Validate[UpdatePassword](); err != nil {
		return web.Fail(err)
	}

	// Mock: the real handler calls auth.UpdatePassword...
	inertia.Flash(r, "status", "Mock: password updated.")

	return web.Back()
}
