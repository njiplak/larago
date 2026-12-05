package middleware

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"
)

// passwordTimeout matches Laravel's default auth.password_timeout.
const passwordTimeout = 3 * time.Hour

// RequirePassword sends users who haven't confirmed their password in the last three hours to the
// confirm page first, like Laravel's password.confirm middleware, and brings them back afterwards.
type RequirePassword struct{}

func (RequirePassword) Handle(r *web.Request, next web.Next) *web.Response {
	confirmedAt, ok := r.Session().Value[int64]("auth.password_confirmed_at")
	if ok && date.Now(r).Sub(time.Unix(confirmedAt, 0)) < passwordTimeout {
		return next(r)
	}

	if r.Method == http.MethodGet {
		// url.intended is where auth.RedirectIntendedRoute sends the user once they confirm...
		r.Session().Put("url.intended", r.FullURL())
	}

	return web.RedirectRoute("password.confirm")
}
