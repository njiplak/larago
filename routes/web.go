package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/home"
	"app/handlers/passwordconfirmations"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/profile"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/verificationlinks"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)

		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("login"))

		route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
		route.Post("/forgot-password", passwordresetlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset-links"))

		route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
		route.Post("/reset-password", passwordresets.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/email/verify", verificationlinks.Create).Name("verification.notice")
		route.Post("/email/verification-notification", verificationlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verificationlinks.Show).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Get("/confirm-password", passwordconfirmations.Create).Name("password.confirm")
		route.Post("/confirm-password", passwordconfirmations.Store)

		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	// Mock: wrap this group in auth.Authenticate{} once sessions.Store really logs users in...
	route.Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Get("/settings/profile", profile.Edit).Name("profile.edit")
		route.Patch("/settings/profile", profile.Update)
		route.Put("/settings/password", passwords.Update)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
