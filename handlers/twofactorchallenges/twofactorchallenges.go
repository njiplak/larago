package twofactorchallenges

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

type Challenge struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

func (f *Challenge) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.When(f.RecoveryCode == "", rule.Required)),
		rule.Field(&f.RecoveryCode, rule.When(f.Code == "", rule.Required)),
	)
}

func Create(r *web.Request) *web.Response {
	if _, ok := actions.PendingLogIn(r); !ok {
		return web.RedirectRoute("login")
	}

	head.Merge(r, head.Head{Title: "Two-factor challenge"})

	return inertia.Render("auth/TwoFactorChallenge")
}

func Store(r *web.Request) *web.Response {
	id, ok := actions.PendingLogIn(r)
	if !ok {
		return expired(r)
	}

	form, err := r.Validate[Challenge]()
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)
	user, err := svc.Users.Find(r, id)
	if db.IsNotFound(err) {
		return expired(r)
	}
	if err != nil {
		return web.Fail(err)
	}

	// The form posts both fields; only a filled recovery code counts as one...
	field, passed := "code", false
	if form.RecoveryCode != "" {
		field = "recovery_code"
		passed, err = svc.TwoFactor.ConsumeRecoveryCode(r, &user, form.RecoveryCode)
	} else {
		passed, err = svc.TwoFactor.VerifyCode(r, &user, form.Code)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !passed {
		if err := svc.Activities.RecordAuth(r, "two-factor-failed", &user, r.IP()); err != nil {
			return web.Fail(err)
		}

		return web.Invalid(field, "The provided code was invalid.")
	}

	if err := actions.FinishLogIn(r, &user); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func expired(r *web.Request) *web.Response {
	actions.ForgetPendingLogIn(r)
	inertia.Flash(r, "status", "Your sign-in timed out. Please log in again.")

	return web.RedirectRoute("login")
}
