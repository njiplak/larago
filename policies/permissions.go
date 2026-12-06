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
// A request made with an API token is also limited to the token's abilities.
func HasPermission(names ...string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		access, err := AccessOf(ctx, user.ID)
		if err != nil {
			return err
		}

		token, viaToken := TokenOf(ctx)
		for _, name := range names {
			if access.Can(name) && (!viaToken || token.Can(name)) {
				return nil
			}
		}

		return auth.Allow(false)
	}
}

type tokenKey struct{}

// WithToken marks ctx as a request made with token, so HasPermission allows only what both the token
// and its user may do.
func WithToken(ctx context.Context, token models.PersonalAccessToken) context.Context {
	return context.WithValue(ctx, tokenKey{}, token)
}

// TokenOf is the API token a request was made with, if it was.
func TokenOf(ctx context.Context) (models.PersonalAccessToken, bool) {
	token, ok := ctx.Value(tokenKey{}).(models.PersonalAccessToken)

	return token, ok
}
