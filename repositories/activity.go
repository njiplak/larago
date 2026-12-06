package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"reflect"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ActivityRepository reads the audit trail. Model changes are written only by the repositories' own
// writes, in the same transaction as the change; the Record methods cover sign-in events, which happen
// inside the framework's auth helpers where no repository write sees them.
type ActivityRepository interface {
	List(ctx context.Context, q ListQuery) (Page[models.Activity], error)
	Rows(ctx context.Context, q ListQuery) (iter.Seq2[models.Activity, error], error)
	Recent(ctx context.Context, limit int) ([]models.Activity, error)
	CountSince(ctx context.Context, since time.Time) (int, error)
	RecordAuth(ctx context.Context, event string, user *models.User, ip string) error
	RecordFailedLogin(ctx context.Context, email, ip string) error
	RecordInvitation(ctx context.Context, email string) error
	Prune(ctx context.Context, before time.Time) (int64, error)
}

type activities struct {
	CRUD[models.Activity, int64]
}

func NewActivities() ActivityRepository {
	return activities{CRUD[models.Activity, int64]{
		With:        []string{"causer"},
		Sorts:       []string{"id", "event", "subject_type", "created_at"},
		DefaultSort: "-id",
		Filters: map[string]Filter[models.Activity]{
			"event":        Exact[models.Activity]("event"),
			"subject_type": Exact[models.Activity]("subject_type"),
			"search":       searchActivities,
		},
	}}
}

func (a activities) Recent(ctx context.Context, limit int) ([]models.Activity, error) {
	return a.Query(ctx).OrderByDesc("id").Limit(limit).Get(ctx)
}

func (a activities) CountSince(ctx context.Context, since time.Time) (int, error) {
	return a.Query(ctx).Where("created_at", ">=", since).Count(ctx)
}

// RecordAuth logs a sign-in event, such as "login" or "password-reset", about user.
func (a activities) RecordAuth(ctx context.Context, event string, user *models.User, ip string) error {
	return record(ctx, event, user, map[string]any{"ip": ip})
}

// RecordFailedLogin logs a login attempt that matched no account, keeping the email that was tried.
func (a activities) RecordFailedLogin(ctx context.Context, email, ip string) error {
	return record[models.User](ctx, "login-failed", nil, map[string]any{"email": email, "ip": ip})
}

// RecordInvitation logs an invitation sent to email, caused by the admin who sent it.
func (a activities) RecordInvitation(ctx context.Context, email string) error {
	return record[models.User](ctx, "user-invited", nil, map[string]any{"email": email})
}

func (a activities) Prune(ctx context.Context, before time.Time) (int64, error) {
	return model.Query[models.Activity]().Where("created_at", "<", before).Delete(ctx)
}

func searchActivities(q *model.Builder[models.Activity], value string) *model.Builder[models.Activity] {
	return q.WhereGroup(func(q *model.Builder[models.Activity]) *model.Builder[models.Activity] {
		return q.WhereLike("description", "%"+value+"%", false).
			OrWhereLike("subject_type", "%"+value+"%", false).
			OrWhereLike("event", "%"+value+"%", false)
	})
}

// record writes one audit entry about subject, caused by the signed-in user when there is one. A nil
// subject logs an event about no particular row.
func record[T any](ctx context.Context, event string, subject *T, properties map[string]any) error {
	activity := models.Activity{
		Description: event,
		Event:       &event,
		Properties:  db.JSON[map[string]any]{V: properties},
	}
	if subject != nil {
		activity.SubjectType = new(model.MorphName[T]())
		activity.SubjectID = new(fmt.Sprint(model.Keys([]T{*subject})[0]))
	}
	if causerID, ok := signedInUserID(ctx); ok {
		activity.CauserType = new(model.MorphName[models.User]())
		activity.CauserID = &causerID
	}

	return model.Create(ctx, &activity)
}

// attributesOf reads a model as its JSON object, so fields tagged json:"-" (password hashes, tokens)
// never reach the audit trail...
func attributesOf[T any](m *T) (map[string]any, error) {
	encoded, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}

	var attributes map[string]any
	if err := json.Unmarshal(encoded, &attributes); err != nil {
		return nil, err
	}

	return attributes, nil
}

func changes(before, after map[string]any) (old, changed map[string]any) {
	old, changed = map[string]any{}, map[string]any{}
	for key, value := range after {
		if key == "updated_at" || reflect.DeepEqual(before[key], value) {
			continue
		}

		old[key] = before[key]
		changed[key] = value
	}

	return old, changed
}

// signedInUserID reads the user from ctx without loading them, and reports false for guests and for
// seeders, commands, and jobs, which have no user.
func signedInUserID(ctx context.Context) (int64, bool) {
	id, err := strconv.ParseInt(auth.ID(ctx), 10, 64)

	return id, err == nil
}
