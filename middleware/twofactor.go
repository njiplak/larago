package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

// TwoFactorAvailable hides the two-factor routes while AUTH_TWO_FACTOR is off.
type TwoFactorAvailable struct{}

func (TwoFactorAvailable) Handle(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).TwoFactor.Available() {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
