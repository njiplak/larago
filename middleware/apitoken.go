package middleware

import (
	"context"
	"net/http"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/repositories"
	"app/services"
)

// tokenFor finds a bearer token's record once per request, since both TokenUser and TokenAbilities need it.
var tokenFor = laravel.OnceFor(func(ctx context.Context, plain string) (*models.PersonalAccessToken, error) {
	token, err := services.From(ctx).Tokens.FindByToken(ctx, plain)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &token, err
})

// TokenUser is the API's request guard, for auth.Via: it signs the request in as the active user who
// owns its bearer token.
func TokenUser(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	token, err := tokenFor(r, plain)
	if err != nil || token == nil {
		return nil, err
	}

	user, err := repositories.AuthUsers{}.Find(r, strconv.FormatInt(token.UserID, 10))
	if err != nil || user == nil {
		return nil, err
	}

	return user, services.From(r).Tokens.Touch(r, token)
}

// TokenAbilities limits an API request to what its token may do. List it after auth.Authenticate.
type TokenAbilities struct{}

func (TokenAbilities) Handle(r *web.Request, next web.Next) *web.Response {
	token, err := tokenFor(r, r.BearerToken())
	if err != nil {
		return web.Fail(err)
	}
	if token == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	return next(r.WithContext(policies.WithToken(r.Context(), *token)))
}
