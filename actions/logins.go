// Package actions holds multi-step operations that several handlers share.
package actions

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// pendingLimit is how long a user who passed the first step has to enter their two-factor code.
const pendingLimit = 5 * time.Minute

// LogIn signs user in after they proved who they are, by password or with a provider. When they've turned
// on two-factor authentication, it starts the challenge instead and reports true, so the caller sends them
// to it; their session starts only once the code is in.
func LogIn(r *web.Request, user *models.User, remember bool) (challenged bool, err error) {
	svc := services.From(r)

	if svc.TwoFactor.Enabled(user) {
		r.Session().Put("login.id", user.ID)
		r.Session().Put("login.remember", remember)
		r.Session().Put("login.at", date.Now(r).Unix())

		return true, nil
	}

	return false, completeLogIn(r, user, remember)
}

// PendingLogIn is the user whose two-factor challenge is under way, unless it timed out.
func PendingLogIn(r *web.Request) (userID int64, ok bool) {
	id, ok := r.Session().Value[int64]("login.id")
	if !ok {
		return 0, false
	}

	startedAt, ok := r.Session().Value[int64]("login.at")

	return id, ok && date.Now(r).Sub(time.Unix(startedAt, 0)) < pendingLimit
}

// FinishLogIn starts the session of a user who passed the two-factor challenge.
func FinishLogIn(r *web.Request, user *models.User) error {
	remember, _ := r.Session().Value[bool]("login.remember")
	ForgetPendingLogIn(r)

	return completeLogIn(r, user, remember)
}

func ForgetPendingLogIn(r *web.Request) {
	r.Session().Forget("login.id", "login.remember", "login.at")
}

func completeLogIn(r *web.Request, user *models.User, remember bool) error {
	if err := auth.Login(r, user, remember); err != nil {
		return err
	}

	return services.From(r).Activities.RecordAuth(r, "login", user, r.IP())
}
