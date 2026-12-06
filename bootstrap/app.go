package bootstrap

import (
	"maps"
	"slices"

	medialibrary "github.com/spatie/laravel-medialibrary-go"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/features"
	"app/jobs"
	"app/listeners"
	appmiddleware "app/middleware"
	"app/models"
	"app/modules"
	"app/policies"
	"app/repositories"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/inbox"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(appmiddleware.AppName{})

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

		NotificationChannels: []notification.Channel{inbox.Channel},
		Features:             features.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)

	access, err := accessOf(r, user)
	if err != nil {
		return nil, err
	}

	avatar, err := avatarOf(r, user)
	if err != nil {
		return nil, err
	}

	settings := services.From(r).Settings

	name, err := settings.Value(r, "app_name", config.From(r).App.Name)
	if err != nil {
		return nil, err
	}

	public, err := settings.Public(r)
	if err != nil {
		return nil, err
	}

	inbox, err := inboxOf(r, user)
	if err != nil {
		return nil, err
	}

	flags, err := flagsOf(r, user)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"name":                  name,
		"settings":              public,
		"status":                r.Session().Get("status"),
		"auth.user":             user,
		"auth.permissions":      access.Permissions,
		"auth.avatar":           avatar,
		"notifications":         inbox,
		"flags":                 flags,
		"navigation":            modules.Navigation(access.Can),
		"features.twoFactor":    services.From(r).TwoFactor.Available(),
		"features.registration": services.From(r).Registration.Mode,
		"features.social":       socialProviders(config.From(r).Social),
	}, nil
}

func accessOf(r *web.Request, user *models.User) (repositories.Access, error) {
	if user == nil {
		return repositories.Access{Permissions: []string{}}, nil
	}

	return policies.AccessOf(r, user.ID)
}

// flagsOf is every feature flag's value: the app-wide ones, and for a signed-in user, theirs.
func flagsOf(r *web.Request, user *models.User) (map[string]any, error) {
	flags, err := feature.All(r)
	if err != nil || user == nil {
		return flags, err
	}

	mine, err := feature.For(user).All(r)
	maps.Copy(flags, mine)

	return flags, err
}

// socialProviders are the providers whose client ID and secret are set, which the login page offers.
func socialProviders(cfg config.Social) []social.Provider {
	providers := []social.Provider{}
	for provider, client := range map[social.Provider]*config.OAuthClient{
		social.Google:    cfg.Google,
		social.GitHub:    cfg.GitHub,
		social.Microsoft: cfg.Microsoft,
	} {
		if client != nil {
			providers = append(providers, provider)
		}
	}
	slices.Sort(providers)

	return providers
}

// recentNotifications is how many notifications the bell lists.
const recentNotifications = 5

// inboxOf is what the bell shows: the unread count and the latest notifications.
func inboxOf(r *web.Request, user *models.User) (inertia.Props, error) {
	if user == nil {
		return inertia.Props{"unread": 0, "recent": []models.Notification{}}, nil
	}

	notifications := services.From(r).Notifications

	unread, err := notifications.UnreadCount(r)
	if err != nil {
		return nil, err
	}

	recent, err := notifications.Recent(r, recentNotifications)

	return inertia.Props{"unread": unread, "recent": recent}, err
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
