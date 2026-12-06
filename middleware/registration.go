package middleware

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/services"
)

// SignUp lets people reach the registration form only as AUTH_REGISTRATION allows: anyone while it's
// open, holders of a signed invitation link while it's invite-only, and no one while it's closed.
type SignUp struct{}

func (SignUp) Handle(r *web.Request, next web.Next) *web.Response {
	switch services.From(r).Registration.Mode {
	case services.RegistrationOpen:
		return next(r)
	case services.RegistrationInvite:
		if !r.HasValidSignature() {
			return web.Abortf(http.StatusForbidden, "Sign-up is by invitation only. Ask an administrator to invite you.")
		}

		return next(r)
	default:
		return web.Abort(http.StatusNotFound)
	}
}

// InviteOnly hides the invitation routes unless sign-up is invite-only.
type InviteOnly struct{}

func (InviteOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if services.From(r).Registration.Mode != services.RegistrationInvite {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

// VerifiedEmail sends users who haven't verified their email to the verification notice while
// AUTH_VERIFY_EMAIL is on. List it after auth.Authenticate.
type VerifiedEmail struct{}

func (VerifiedEmail) Handle(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Registration.VerifyEmail {
		return next(r)
	}

	return auth.RequireVerifiedEmail{}.Handle(r, next)
}
