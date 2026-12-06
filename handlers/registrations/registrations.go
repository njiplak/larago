package registrations

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/notifications"
	"app/services"
)

type Register struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Register"})

	return inertia.Render("auth/Register", inertia.Props{"invitedEmail": invitedEmail(r)})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}
	if invited := invitedEmail(r); invited != "" && form.Email != invited {
		return web.Invalid("email", "Use the email address your invitation was sent to.")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := svc.Users.Register(r, &user, svc.Registration.DefaultRole); err != nil {
		return web.Fail(err)
	}

	admins, err := svc.Users.SuperAdmins(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := notification.QueueAll(r, notifications.UserRegistered{User: user}, admins); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if err := auth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

// invitedEmail is the address an invitation link was signed for, or "" outside invite-only sign-up. The
// SignUp middleware has already checked the link's signature, which covers its email parameter.
func invitedEmail(r *web.Request) string {
	if services.From(r).Registration.Mode != services.RegistrationInvite {
		return ""
	}

	return strings.ToLower(r.URL.Query().Get("email"))
}
