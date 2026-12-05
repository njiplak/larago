package twofactorchallenges

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
)

// pendingLimit is how long a user who passed the password step has to enter their code.
const pendingLimit = 5 * time.Minute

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
	if _, ok := pendingUserID(r); !ok {
		return web.RedirectRoute("login")
	}

	head.Merge(r, head.Head{Title: "Two-factor challenge"})

	return inertia.Render("auth/TwoFactorChallenge")
}

func Store(r *web.Request) *web.Response {
	id, ok := pendingUserID(r)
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
		return web.Invalid(field, "The provided code was invalid.")
	}

	remember, _ := r.Session().Value[bool]("login.remember")
	r.Session().Forget("login.id", "login.remember", "login.at")

	if err := auth.Login(r, &user, remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func pendingUserID(r *web.Request) (int64, bool) {
	id, ok := r.Session().Value[int64]("login.id")
	if !ok {
		return 0, false
	}

	startedAt, ok := r.Session().Value[int64]("login.at")

	return id, ok && date.Now(r).Sub(time.Unix(startedAt, 0)) < pendingLimit
}

func expired(r *web.Request) *web.Response {
	r.Session().Forget("login.id", "login.remember", "login.at")
	inertia.Flash(r, "status", "Your sign-in timed out. Please log in again.")

	return web.RedirectRoute("login")
}
