package models

import (
	"slices"
	"time"

	"go.laravel.com/db"
)

// PersonalAccessToken lets an API client act as its user, limited to its abilities: permission names the
// user held when they created it. Token is the SHA-256 hash of the secret, which is shown only once.
type PersonalAccessToken struct {
	ID         int64             `json:"id"`
	UserID     int64             `json:"user_id"`
	Name       string            `json:"name"`
	Token      string            `json:"-"`
	Abilities  db.JSON[[]string] `json:"abilities"`
	LastUsedAt *time.Time        `json:"last_used_at"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

func (t PersonalAccessToken) Can(permission string) bool {
	return slices.Contains(t.Abilities.V, permission)
}
