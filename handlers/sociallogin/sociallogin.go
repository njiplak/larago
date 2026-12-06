package sociallogin

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/inertia"
	"go.laravel.com/notification"
	"go.laravel.com/web"

	"app/actions"
	"app/notifications"
	"app/repositories"
	"app/services"
)

// Redirect sends the user to the provider's login page. A provider whose client ID and secret aren't set
// is a 404, so social login stays off until you configure one.
func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Provider(r.PathValue("provider")))
}

// Callback signs in the user the provider sends back, creating their account if sign-up is open.
func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if errors.Is(err, social.ErrDenied) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)
	signUp := repositories.SocialSignUp{
		Allowed:     svc.Registration.Mode == services.RegistrationOpen,
		DefaultRole: svc.Registration.DefaultRole,
	}

	user, created, err := svc.Users.FromProvider(r, profile, signUp)
	var refusal repositories.UserMessageError
	if errors.As(err, &refusal) {
		inertia.Flash(r, "status", refusal.Message)

		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	if created {
		admins, err := svc.Users.SuperAdmins(r)
		if err != nil {
			return web.Fail(err)
		}
		if err := notification.QueueAll(r, notifications.UserRegistered{User: *user}, admins); err != nil {
			return web.Fail(err)
		}
	}

	challenged, err := actions.LogIn(r, user, true)
	if err != nil {
		return web.Fail(err)
	}
	if challenged {
		return web.RedirectRoute("two-factor.login")
	}

	return auth.RedirectIntendedRoute("dashboard")
}
