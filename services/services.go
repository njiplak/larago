package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/repositories"
)

type Services struct {
	Admin Admin

	Users       repositories.UserRepository
	Roles       repositories.RoleRepository
	Permissions repositories.PermissionRepository
	Media       repositories.MediaRepository
	Activities  repositories.ActivityRepository
	TwoFactor   repositories.TwoFactorRepository
	Settings    repositories.SettingRepository
}

// Admin is the account the rbac seeder creates; an empty Password makes the seeder generate one.
type Admin struct {
	Name     string
	Email    string
	Password string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Admin: Admin{
			Name:     env.String("ADMIN_NAME", "Administrator"),
			Email:    env.String("ADMIN_EMAIL", "admin@example.com"),
			Password: env.String("ADMIN_PASSWORD", ""),
		},

		Users:       repositories.NewUsers(),
		Roles:       repositories.NewRoles(),
		Permissions: repositories.NewPermissions(),
		Media:       repositories.NewMedia(),
		Activities:  repositories.NewActivities(),
		TwoFactor:   repositories.NewTwoFactor(env.Bool("AUTH_TWO_FACTOR", false)),
		Settings:    repositories.NewSettings(),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
