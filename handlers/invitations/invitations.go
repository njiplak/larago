package invitations

import (
	"time"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/services"
)

// linkLifetime is how long an invitation link stays valid.
const linkLifetime = 7 * 24 * time.Hour

type Invitation struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *Invitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255),
			model.Unique[models.User]().Message("That email already has an account."),
		),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("setting/users/Invite")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Invitation]()
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)

	link, err := urls.TemporarySignedRoute(r, "register", linkLifetime, "email", form.Email)
	if err != nil {
		return web.Fail(err)
	}

	appName, err := svc.Settings.Value(r, "app_name", config.From(r).App.Name)
	if err != nil {
		return web.Fail(err)
	}

	invitation := mails.Invitation{AppName: appName, InvitedBy: models.CurrentUser(r).Name, URL: link}
	if err := mail.To(mail.Addr(form.Email)).Queue(r, invitation); err != nil {
		return web.Fail(err)
	}

	if err := svc.Activities.RecordInvitation(r, form.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Invitation sent to "+form.Email+".")

	return web.RedirectRoute("setting.users.index")
}
