package devicesessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type LogoutOtherDevices struct {
	Password string `json:"password"`
}

func (f *LogoutOtherDevices) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

// Destroy logs the user out everywhere but here. Rehashing the password changes the fingerprint every
// session and "remember me" cookie carries, which logs those devices out on their next request; the
// session rows go too, so the list on the security page empties at once.
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[LogoutOtherDevices]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)
	user := models.CurrentUser(r)

	if err := svc.Sessions.DeleteOthers(r, user.ID, r.Session().ID()); err != nil {
		return web.Fail(err)
	}

	if err := svc.Activities.RecordAuth(r, "logout-other-devices", user, r.IP()); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "You're logged out on your other devices.")

	return web.Back()
}
