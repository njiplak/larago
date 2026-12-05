package bootstrap

import (
	medialibrary "github.com/spatie/laravel-medialibrary-go"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,
		Morphs:     []any{models.User{}},
		Users:      []laravel.UserProvider{laravel.Users[models.User](repositories.AuthUsers{})},

		Packages: []laravel.Package{
			medialibrary.New(func(cfg *medialibrary.Config) {
				cfg.Profiles[model.MorphName[models.User]()] = models.UserMedia
			}),
		},

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)

	permissions, err := permissionsOf(r, user)
	if err != nil {
		return nil, err
	}

	avatar, err := avatarOf(r, user)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"name":               config.From(r).App.Name,
		"status":             r.Session().Get("status"),
		"auth.user":          user,
		"auth.permissions":   permissions,
		"auth.avatar":        avatar,
		"features.twoFactor": services.From(r).TwoFactor.Available(),
	}, nil
}

func permissionsOf(r *web.Request, user *models.User) ([]string, error) {
	if user == nil {
		return []string{}, nil
	}

	access, err := policies.AccessOf(r, user.ID)

	return access.Permissions, err
}

func avatarOf(r *web.Request, user *models.User) (string, error) {
	if user == nil {
		return "", nil
	}

	owner, err := medialibrary.OwnerOf(user)
	if err != nil {
		return "", err
	}

	return services.From(r).Media.FirstURL(r, owner, models.AvatarCollection, "thumb")
}
