package repositories

import (
	"context"
	"encoding/json"
	"reflect"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ActivityRepository reads the audit trail. It has no writes because the trail is written only by the
// repositories' own writes, in the same transaction as the change it describes.
type ActivityRepository interface {
	List(ctx context.Context, q ListQuery) (Page[models.Activity], error)
}

type activities struct {
	CRUD[models.Activity]
}

func NewActivities() ActivityRepository {
	return activities{CRUD[models.Activity]{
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

func searchActivities(q *model.Builder[models.Activity], value string) *model.Builder[models.Activity] {
	return q.WhereGroup(func(q *model.Builder[models.Activity]) *model.Builder[models.Activity] {
		return q.WhereLike("description", "%"+value+"%", false).
			OrWhereLike("subject_type", "%"+value+"%", false).
			OrWhereLike("event", "%"+value+"%", false)
	})
}

// record writes one audit entry about subject, caused by the signed-in user when there is one.
func record[T any](ctx context.Context, event string, subject *T, properties map[string]any) error {
	activity := models.Activity{
		Description: event,
		Event:       &event,
		SubjectType: new(model.MorphName[T]()),
		Properties:  db.JSON[map[string]any]{V: properties},
	}
	if id, ok := model.Keys([]T{*subject})[0].(int64); ok {
		activity.SubjectID = &id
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
