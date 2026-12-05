package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/activities"
	"app/handlers/avatars"
	"app/handlers/bulkpermissiondeletions"
	"app/handlers/bulkroledeletions"
	"app/handlers/bulksettingdeletions"
	"app/handlers/bulkuserdeletions"
	"app/handlers/dashboard"
	"app/handlers/home"
	"app/handlers/passwordconfirmations"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/permissions"
	"app/handlers/profile"
	"app/handlers/recoverycodes"
	"app/handlers/registrations"
	"app/handlers/roles"
	"app/handlers/sessions"
	"app/handlers/settingrestorations"
	"app/handlers/settings"
	"app/handlers/twofactor"
	"app/handlers/twofactorchallenges"
	"app/handlers/twofactorconfirmations"
	"app/handlers/twofactorresets"
	"app/handlers/userrestorations"
	"app/handlers/users"
	"app/handlers/verificationlinks"
	appmiddleware "app/middleware"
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

		route.Get("/two-factor-challenge", twofactorchallenges.Create).Name("two-factor.login").
			Middleware(appmiddleware.TwoFactorAvailable{})
		route.Post("/two-factor-challenge", twofactorchallenges.Store).
			Middleware(appmiddleware.TwoFactorAvailable{}, middleware.ThrottlePerMinute(6).WithBucket("two-factor"))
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

		route.Post("/settings/avatar", avatars.Store).Name("avatar.store")
		route.Delete("/settings/avatar", avatars.Destroy).Name("avatar.destroy")
	})

	route.Prefix("/settings/two-factor").Name("two-factor.").
		Middleware(auth.Authenticate{}, appmiddleware.TwoFactorAvailable{}, appmiddleware.RequirePassword{}).
		Group(func(route *routing.Router) {
			route.Get("/", twofactor.Show).Name("show")
			route.Post("/", twofactor.Store).Name("enable")
			route.Delete("/", twofactor.Destroy).Name("disable")
			route.Post("/confirmation", twofactorconfirmations.Store).Name("confirm")
			route.Post("/recovery-codes", recoverycodes.Store).Name("recovery-codes")
		})

	route.Prefix("/setting/roles").Name("setting.roles.").Where("role", routing.Number).
		Middleware(auth.Authenticate{}).
		Group(func(route *routing.Router) {
			route.Get("/", roles.Index).Name("index").Middleware(appmiddleware.Permission{"role.view"})
			route.Get("/create", roles.Create).Name("create").Middleware(appmiddleware.Permission{"role.create"})
			route.Post("/", roles.Store).Name("store").Middleware(appmiddleware.Permission{"role.create"})
			route.Get("/{role}/edit", roles.Edit).Name("edit").Middleware(appmiddleware.Permission{"role.update"})
			route.Put("/{role}", roles.Update).Name("update").Middleware(appmiddleware.Permission{"role.update"})
			route.Delete("/{role}", roles.Destroy).Name("destroy").Middleware(appmiddleware.Permission{"role.delete"})
			route.Post("/bulk-delete", bulkroledeletions.Store).Name("bulk-delete").Middleware(appmiddleware.Permission{"role.delete"})
		})

	route.Prefix("/setting/users").Name("setting.users.").Where("user", routing.Number).
		Middleware(auth.Authenticate{}).
		Group(func(route *routing.Router) {
			route.Get("/", users.Index).Name("index").Middleware(appmiddleware.Permission{"user.view"})
			route.Get("/create", users.Create).Name("create").Middleware(appmiddleware.Permission{"user.create"})
			route.Post("/", users.Store).Name("store").Middleware(appmiddleware.Permission{"user.create"})
			route.Get("/{user}/edit", users.Edit).Name("edit").Middleware(appmiddleware.Permission{"user.update"})
			route.Put("/{user}", users.Update).Name("update").Middleware(appmiddleware.Permission{"user.update"})
			route.Delete("/{user}", users.Destroy).Name("destroy").Middleware(appmiddleware.Permission{"user.delete"})
			route.Post("/{user}/restore", userrestorations.Store).Name("restore").Middleware(appmiddleware.Permission{"user.delete"})
			route.Post("/{user}/two-factor-reset", twofactorresets.Store).Name("two-factor-reset").
				Middleware(appmiddleware.Permission{"user.update"}, appmiddleware.TwoFactorAvailable{})
			route.Post("/bulk-delete", bulkuserdeletions.Store).Name("bulk-delete").Middleware(appmiddleware.Permission{"user.delete"})
		})

	route.Prefix("/setting/permissions").Name("setting.permissions.").Where("permission", routing.Number).
		Middleware(auth.Authenticate{}).
		Group(func(route *routing.Router) {
			route.Get("/", permissions.Index).Name("index").Middleware(appmiddleware.Permission{"permission.view"})
			route.Get("/create", permissions.Create).Name("create").Middleware(appmiddleware.Permission{"permission.create"})
			route.Post("/", permissions.Store).Name("store").Middleware(appmiddleware.Permission{"permission.create"})
			route.Get("/{permission}/edit", permissions.Edit).Name("edit").Middleware(appmiddleware.Permission{"permission.update"})
			route.Put("/{permission}", permissions.Update).Name("update").Middleware(appmiddleware.Permission{"permission.update"})
			route.Delete("/{permission}", permissions.Destroy).Name("destroy").Middleware(appmiddleware.Permission{"permission.delete"})
			route.Post("/bulk-delete", bulkpermissiondeletions.Store).Name("bulk-delete").Middleware(appmiddleware.Permission{"permission.delete"})
		})

	route.Prefix("/setting/settings").Name("setting.settings.").Where("setting", routing.Number).
		Middleware(auth.Authenticate{}).
		Group(func(route *routing.Router) {
			route.Get("/", settings.Index).Name("index").Middleware(appmiddleware.Permission{"setting.view"})
			route.Get("/create", settings.Create).Name("create").Middleware(appmiddleware.Permission{"setting.create"})
			route.Post("/", settings.Store).Name("store").Middleware(appmiddleware.Permission{"setting.create"})
			route.Get("/{setting}/edit", settings.Edit).Name("edit").Middleware(appmiddleware.Permission{"setting.update"})
			route.Put("/{setting}", settings.Update).Name("update").Middleware(appmiddleware.Permission{"setting.update"})
			route.Delete("/{setting}", settings.Destroy).Name("destroy").Middleware(appmiddleware.Permission{"setting.delete"})
			route.Post("/{setting}/restore", settingrestorations.Store).Name("restore").Middleware(appmiddleware.Permission{"setting.delete"})
			route.Post("/bulk-delete", bulksettingdeletions.Store).Name("bulk-delete").Middleware(appmiddleware.Permission{"setting.delete"})
		})

	route.Get("/setting/activities", activities.Index).Name("setting.activities.index").
		Middleware(auth.Authenticate{}, appmiddleware.Permission{"activity.view"})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Get("/settings/profile", profile.Edit).Name("profile.edit")
		route.Patch("/settings/profile", profile.Update)
		route.Put("/settings/password", passwords.Update)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
