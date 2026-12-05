package middleware

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/policies"
)

// Permission forbids users holding none of its names, like Spatie's permission:a|b route middleware.
// It reads the signed-in user, so list it after auth.Authenticate.
type Permission []string

func (names Permission) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, policies.HasPermission(names...)); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
