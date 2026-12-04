package sessions

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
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

	// Mock: the real login calls auth.Attempt and returns auth.RedirectIntendedRoute("dashboard")...
	inertia.Flash(r, "status", "Mock: logged in as "+form.Email+".")

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	// Mock: the real logout calls auth.Logout and inertia.ClearHistory...
	inertia.Flash(r, "status", "Mock: logged out.")

	return web.RedirectRoute("home")
}
