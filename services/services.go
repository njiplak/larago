package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/repositories"
)

type Services struct {
	Admin        Admin
	Registration Registration

	Users         repositories.UserRepository
	Roles         repositories.RoleRepository
	Permissions   repositories.PermissionRepository
	Media         repositories.MediaRepository
	Activities    repositories.ActivityRepository
	TwoFactor     repositories.TwoFactorRepository
	Settings      repositories.SettingRepository
	Notifications repositories.NotificationRepository
	Sessions      repositories.SessionRepository
	Tokens        repositories.TokenRepository
}

// Registration decides who may sign up: anyone ("open"), only people holding an invitation link
// ("invite"), or no one ("closed"), so admins create every account. DefaultRole names the role each
// new sign-up gets, and VerifyEmail keeps unverified users out of the app until they confirm their email.
type Registration struct {
	Mode        string
	DefaultRole string
	VerifyEmail bool
}

const (
	RegistrationOpen   = "open"
	RegistrationInvite = "invite"
	RegistrationClosed = "closed"
)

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
		Registration: Registration{
			Mode:        registrationMode(env.String("AUTH_REGISTRATION", RegistrationOpen)),
			DefaultRole: env.String("AUTH_DEFAULT_ROLE", ""),
			VerifyEmail: env.Bool("AUTH_VERIFY_EMAIL", false),
		},

		Users:         repositories.NewUsers(),
		Roles:         repositories.NewRoles(),
		Permissions:   repositories.NewPermissions(),
		Media:         repositories.NewMedia(),
		Activities:    repositories.NewActivities(),
		TwoFactor:     repositories.NewTwoFactor(env.Bool("AUTH_TWO_FACTOR", false)),
		Settings:      repositories.NewSettings(),
		Notifications: repositories.NewNotifications(),
		Sessions:      repositories.NewSessions(),
		Tokens:        repositories.NewTokens(),
	}
}

// registrationMode reads AUTH_REGISTRATION, closing sign-up for a value it doesn't know rather than
// opening it by mistake.
func registrationMode(mode string) string {
	if mode == RegistrationOpen || mode == RegistrationInvite {
		return mode
	}

	return RegistrationClosed
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
