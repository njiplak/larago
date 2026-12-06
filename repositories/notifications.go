package repositories

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// NotificationRepository reads and marks the signed-in user's inbox. The inbox channel writes the entries,
// and marking them read isn't logged: it's the user's own reading, not a change to the app's data.
type NotificationRepository interface {
	List(ctx context.Context, q ListQuery) (Page[models.Notification], error)
	Recent(ctx context.Context, limit int) ([]models.Notification, error)
	UnreadCount(ctx context.Context) (int, error)
	MarkRead(ctx context.Context, id any) (models.Notification, error)
	MarkAllRead(ctx context.Context) (int64, error)
}

type notifications struct {
	CRUD[models.Notification, int64]
}

func NewNotifications() NotificationRepository {
	return notifications{CRUD[models.Notification, int64]{
		Sorts:       []string{"id", "created_at", "read_at"},
		DefaultSort: "-id",
		Filters:     map[string]Filter[models.Notification]{"unread": unreadNotifications},
		Scope:       OwnedBySignedInUser[models.Notification],
	}}
}

func (n notifications) Recent(ctx context.Context, limit int) ([]models.Notification, error) {
	return n.Query(ctx).OrderByDesc("id").Limit(limit).Get(ctx)
}

func (n notifications) UnreadCount(ctx context.Context) (int, error) {
	return n.Query(ctx).WhereNull("read_at").Count(ctx)
}

func (n notifications) MarkRead(ctx context.Context, id any) (models.Notification, error) {
	notification, err := n.Find(ctx, id)
	if err != nil || notification.ReadAt != nil {
		return notification, err
	}

	return notification, model.Update(ctx, &notification, db.Values{"read_at": date.Now(ctx)})
}

func (n notifications) MarkAllRead(ctx context.Context) (int64, error) {
	return n.Query(ctx).WhereNull("read_at").Update(ctx, db.Values{"read_at": date.Now(ctx)})
}

func unreadNotifications(q *model.Builder[models.Notification], value string) *model.Builder[models.Notification] {
	if value == "1" || value == "true" {
		return q.WhereNull("read_at")
	}

	return q
}
