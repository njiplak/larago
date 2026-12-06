package repositories

import (
	"cmp"
	"context"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

// SessionRepository lists and ends a user's signed-in browsers. Only the database session driver keeps
// sessions where they can be listed, so with any other driver Available is false and the lists are empty.
type SessionRepository interface {
	Available(ctx context.Context) bool
	ForUser(ctx context.Context, userID int64, currentID string) ([]DeviceSession, error)
	DeleteOthers(ctx context.Context, userID int64, currentID string) error
	DeleteAll(ctx context.Context, userID int64) error
}

// DeviceSession is one browser the user is signed in on, as its latest request left it.
type DeviceSession struct {
	ID           string    `json:"-"`
	IPAddress    *string   `json:"ip_address"`
	UserAgent    *string   `json:"user_agent"`
	LastActivity time.Time `json:"last_activity"`
	Current      bool      `json:"current" db:"-"`
}

type sessions struct{}

func NewSessions() SessionRepository {
	return sessions{}
}

func (sessions) Available(ctx context.Context) bool {
	return config.From(ctx).Session.Driver == "database"
}

func (s sessions) ForUser(ctx context.Context, userID int64, currentID string) ([]DeviceSession, error) {
	if !s.Available(ctx) {
		return []DeviceSession{}, nil
	}

	devices, err := s.table(ctx).
		Select("id", "ip_address", "user_agent", "last_activity").
		WhereEq("user_id", userID).
		OrderByDesc("last_activity").
		Get[DeviceSession](ctx)
	for i := range devices {
		devices[i].Current = devices[i].ID == currentID
	}

	return devices, err
}

func (s sessions) DeleteOthers(ctx context.Context, userID int64, currentID string) error {
	if !s.Available(ctx) {
		return nil
	}

	_, err := s.table(ctx).WhereEq("user_id", userID).Where("id", "<>", currentID).Delete(ctx)

	return err
}

func (s sessions) DeleteAll(ctx context.Context, userID int64) error {
	if !s.Available(ctx) {
		return nil
	}

	_, err := s.table(ctx).WhereEq("user_id", userID).Delete(ctx)

	return err
}

func (sessions) table(ctx context.Context) *db.Query {
	return db.Table(cmp.Or(config.From(ctx).Session.Table, "sessions"))
}
