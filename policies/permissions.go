package policies

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"

	"app/models"
	"app/repositories"
	"app/services"
)

// AccessOf loads what a user may do once per request, however many route guards, abilities, and shared
// props ask.
var AccessOf = laravel.OnceFor(func(ctx context.Context, userID int64) (repositories.Access, error) {
	return services.From(ctx).Users.Access(ctx, &models.User{ID: userID})
})

// HasPermission allows users holding any of names, directly or through a role, like Spatie's hasAnyPermission.
func HasPermission(names ...string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		access, err := AccessOf(ctx, user.ID)
		if err != nil {
			return err
		}

		for _, name := range names {
			if access.Can(name) {
				return nil
			}
		}

		return auth.Allow(false)
	}
}
