package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/activities"
	"app/handlers/activityexports"
	"app/handlers/apitokens"
	"app/handlers/avatars"
	"app/handlers/bulknotificationreads"
	"app/handlers/bulkpermissiondeletions"
	"app/handlers/bulkroledeletions"
	"app/handlers/bulksettingdeletions"
	"app/handlers/bulkuserdeletions"
	"app/handlers/dashboard"
	"app/handlers/devicesessions"
	"app/handlers/home"
	"app/handlers/invitations"
	"app/handlers/notifications"
	"app/handlers/passwordconfirmations"
	"app/handlers/passwordresetlinks"
	"app/handlers/passwordresets"
	"app/handlers/passwords"
	"app/handlers/permissionexports"
	"app/handlers/permissions"
	"app/handlers/profile"
	"app/handlers/recoverycodes"
	"app/handlers/registrations"
	"app/handlers/roleexports"
	"app/handlers/roles"
	"app/handlers/security"
	"app/handlers/sessions"
	"app/handlers/settingexports"
	"app/handlers/settingrestorations"
	"app/handlers/settings"
	"app/handlers/sociallogin"
	"app/handlers/twofactor"
	"app/handlers/twofactorchallenges"
	"app/handlers/twofactorconfirmations"
	"app/handlers/twofactorresets"
	"app/handlers/userexports"
	"app/handlers/userrestorations"
	"app/handlers/users"
	"app/handlers/verificationlinks"
	appmiddleware "app/middleware"
	"app/modules"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register").Middleware(appmiddleware.SignUp{})
		route.Post("/register", registrations.Store).
			Middleware(appmiddleware.SignUp{}, middleware.ThrottlePerMinute(6).WithBucket("register"))

		route.Get("/auth/{provider}/redirect", sociallogin.Redirect).Name("social.redirect")
		route.Get("/auth/{provider}/callback", sociallogin.Callback).Name("social.callback").
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("social-login"))

		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("login"))

		route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
		route.Post("/forgot-password", passwordresetlinks.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset-links"))

		route.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
		route.Post("/reset-password", passwordresets.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-resets"))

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
		route.Post("/confirm-password", passwordconfirmations.Store).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-confirmations"))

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

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/settings/profile", profile.Edit).Name("profile.edit")
		route.Patch("/settings/profile", profile.Update)
		route.Put("/settings/password", passwords.Update)

		route.Get("/settings/security", security.Show).Name("security.show")
		route.Delete("/settings/sessions", devicesessions.Destroy).Name("sessions.destroy").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("logout-other-devices"))
		route.Delete("/settings/account", accounts.Destroy).Name("account.destroy").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("account-deletions"))
	})

	// app holds the pages that need a verified email while AUTH_VERIFY_EMAIL is on; account settings stay
	// outside it, so an unverified user can still correct their address.
	app := route.Middleware(auth.Authenticate{}, appmiddleware.VerifiedEmail{})

	app.Get("/dashboard", dashboard.Show).Name("dashboard")

	app.Get("/notifications", notifications.Index).Name("notifications.index").WithHead(head.Head{Title: "Notifications"})
	app.Patch("/notifications/{notification}", notifications.Update).Name("notifications.update").
		Where("notification", routing.Number)
	app.Post("/notifications/read-all", bulknotificationreads.Store).Name("notifications.read-all")

	app.Get("/settings/api-tokens", apitokens.Index).Name("api-tokens.index").WithHead(head.Head{Title: "API tokens"})
	app.Post("/settings/api-tokens", apitokens.Store).Name("api-tokens.store")
	app.Delete("/settings/api-tokens/{token}", apitokens.Destroy).Name("api-tokens.destroy").
		Where("token", routing.Number)

	app.Prefix("/setting").Name("setting.").
		Where("user", routing.Number).Where("role", routing.Number).
		Where("permission", routing.Number).Where("setting", routing.Number).
		Group(func(route *routing.Router) {
			resource(route, "users", modules.Users, routing.Resource{
				Index: users.Index, Create: users.Create, Store: users.Store,
				Edit: users.Edit, Update: users.Update, Destroy: users.Destroy,
			})
			route.Post("/users/{user}/restore", userrestorations.Store).Name("users.restore").
				Middleware(can(modules.Users, modules.Delete))
			route.Post("/users/{user}/two-factor-reset", twofactorresets.Store).Name("users.two-factor-reset").
				Middleware(can(modules.Users, modules.Update), appmiddleware.TwoFactorAvailable{})
			route.Post("/users/bulk-delete", bulkuserdeletions.Store).Name("users.bulk-delete").
				Middleware(can(modules.Users, modules.Delete))
			route.Get("/users/export", userexports.Show).Name("users.export").Middleware(can(modules.Users, modules.View))
			route.Get("/users/invitations/create", invitations.Create).Name("users.invitations.create").
				WithHead(head.Head{Title: "Invite"}).
				Middleware(can(modules.Users, modules.Create), appmiddleware.InviteOnly{})
			route.Post("/users/invitations", invitations.Store).Name("users.invitations.store").
				Middleware(can(modules.Users, modules.Create), appmiddleware.InviteOnly{})

			resource(route, "roles", modules.Roles, routing.Resource{
				Index: roles.Index, Create: roles.Create, Store: roles.Store,
				Edit: roles.Edit, Update: roles.Update, Destroy: roles.Destroy,
			})
			route.Post("/roles/bulk-delete", bulkroledeletions.Store).Name("roles.bulk-delete").
				Middleware(can(modules.Roles, modules.Delete))
			route.Get("/roles/export", roleexports.Show).Name("roles.export").Middleware(can(modules.Roles, modules.View))

			resource(route, "permissions", modules.Permissions, routing.Resource{
				Index: permissions.Index, Create: permissions.Create, Store: permissions.Store,
				Edit: permissions.Edit, Update: permissions.Update, Destroy: permissions.Destroy,
			})
			route.Post("/permissions/bulk-delete", bulkpermissiondeletions.Store).Name("permissions.bulk-delete").
				Middleware(can(modules.Permissions, modules.Delete))
			route.Get("/permissions/export", permissionexports.Show).Name("permissions.export").
				Middleware(can(modules.Permissions, modules.View))

			resource(route, "settings", modules.Settings, routing.Resource{
				Index: settings.Index, Create: settings.Create, Store: settings.Store,
				Edit: settings.Edit, Update: settings.Update, Destroy: settings.Destroy,
			})
			route.Post("/settings/{setting}/restore", settingrestorations.Store).Name("settings.restore").
				Middleware(can(modules.Settings, modules.Delete))
			route.Post("/settings/bulk-delete", bulksettingdeletions.Store).Name("settings.bulk-delete").
				Middleware(can(modules.Settings, modules.Delete))
			route.Get("/settings/export", settingexports.Show).Name("settings.export").
				Middleware(can(modules.Settings, modules.View))

			resource(route, "activities", modules.Activities, routing.Resource{Index: activities.Index})
			route.Get("/activities/export", activityexports.Show).Name("activities.export").
				Middleware(can(modules.Activities, modules.View))
		})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// resource registers a module's resource routes, each behind the permission for its action: index and
// show need <module>.view, create and store <module>.create, edit and update <module>.update, and destroy
// <module>.delete. Pass only the handlers the module has. Its pages are titled with the module's sidebar
// title, which a handler may replace.
func resource(route *routing.Router, name string, module modules.Module, handlers routing.Resource) {
	route = route.WithHead(head.Head{Title: module.Nav.Title})

	byAction := []struct {
		action   string
		handlers routing.Resource
	}{
		{modules.View, routing.Resource{Index: handlers.Index, Show: handlers.Show}},
		{modules.Create, routing.Resource{Create: handlers.Create, Store: handlers.Store}},
		{modules.Update, routing.Resource{Edit: handlers.Edit, Update: handlers.Update}},
		{modules.Delete, routing.Resource{Destroy: handlers.Destroy}},
	}

	for _, group := range byAction {
		group.handlers.Parameter = handlers.Parameter
		route.Middleware(can(module, group.action)).Resource(name, group.handlers)
	}
}

func can(module modules.Module, action string) appmiddleware.Permission {
	return appmiddleware.Permission{module.Permission(action)}
}
