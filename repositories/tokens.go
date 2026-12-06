package repositories

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// touchEvery is how stale a token's last_used_at may get before a request updates it, so a busy client
// doesn't write on every call.
const touchEvery = time.Minute

// TokenRepository issues and revokes the signed-in user's API tokens, and finds the token behind an API
// request. Only the hash of each token is stored.
type TokenRepository interface {
	Mine(ctx context.Context) ([]models.PersonalAccessToken, error)
	Issue(ctx context.Context, user *models.User, name string, abilities []string) (string, error)
	Revoke(ctx context.Context, id any) error
	RevokeAll(ctx context.Context, userID int64) error
	FindByToken(ctx context.Context, plain string) (models.PersonalAccessToken, error)
	Touch(ctx context.Context, token *models.PersonalAccessToken) error
}

type tokens struct {
	CRUD[models.PersonalAccessToken, int64]
}

func NewTokens() TokenRepository {
	return tokens{CRUD[models.PersonalAccessToken, int64]{
		Sorts: []string{"id", "name", "last_used_at", "created_at"},
		Scope: OwnedBySignedInUser[models.PersonalAccessToken],
	}}
}

func (t tokens) Mine(ctx context.Context) ([]models.PersonalAccessToken, error) {
	return t.Query(ctx).OrderByDesc("id").Get(ctx)
}

// Issue creates a token for user and returns its secret, which can't be read back later.
func (t tokens) Issue(ctx context.Context, user *models.User, name string, abilities []string) (string, error) {
	plain := rand.Text()
	token := models.PersonalAccessToken{
		UserID:    user.ID,
		Name:      name,
		Token:     hashToken(plain),
		Abilities: db.JSON[[]string]{V: abilities},
	}

	return plain, t.Create(ctx, &token)
}

func (t tokens) Revoke(ctx context.Context, id any) error {
	return t.Delete(ctx, id)
}

func (t tokens) RevokeAll(ctx context.Context, userID int64) error {
	_, err := model.Query[models.PersonalAccessToken]().WhereEq("user_id", userID).Delete(ctx)

	return err
}

// FindByToken finds a token by its secret, whoever's it is; it's how an API request authenticates.
func (t tokens) FindByToken(ctx context.Context, plain string) (models.PersonalAccessToken, error) {
	return model.Query[models.PersonalAccessToken]().WhereEq("token", hashToken(plain)).First(ctx)
}

func (t tokens) Touch(ctx context.Context, token *models.PersonalAccessToken) error {
	now := date.Now(ctx)
	if token.LastUsedAt != nil && now.Sub(*token.LastUsedAt) < touchEvery {
		return nil
	}

	return model.Update(ctx, token, db.Values{"last_used_at": now})
}

// hashToken is the SHA-256 of a token's secret. The secret is long and random, so a fast hash is enough,
// and unlike bcrypt it lets the database look the token up by its hash.
func hashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
