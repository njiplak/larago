package repositories

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type SettingRepository interface {
	Repository[models.Setting]
	Value(ctx context.Context, key, fallback string) (string, error)
	Put(ctx context.Context, key, value string) error
	HasTrashedKey(ctx context.Context, key string) (bool, error)
}

type settings struct {
	CRUD[models.Setting]
}

func NewSettings() SettingRepository {
	return settings{CRUD[models.Setting]{
		Sorts:       []string{"id", "key", "value", "created_at", "updated_at"},
		SoftDeletes: true,
		Filters: map[string]Filter[models.Setting]{
			"key":    Partial[models.Setting]("key"),
			"value":  Partial[models.Setting]("value"),
			"search": searchSettings,
		},
	}}
}

// settingValue reads each key at most once per request, however many places ask for it.
var settingValue = laravel.OnceFor(func(ctx context.Context, key string) (*string, error) {
	setting, err := model.Query[models.Setting]().WhereNull("deleted_at").WhereEq("key", key).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return setting.Value, nil
})

// Value is the setting stored under key, or fallback when the key is missing, deleted, or empty.
func (s settings) Value(ctx context.Context, key, fallback string) (string, error) {
	value, err := settingValue(ctx, key)
	if err != nil || value == nil {
		return fallback, err
	}

	return *value, nil
}

// Put stores value under key for seeders, restoring the setting if someone deleted it: a soft-deleted
// row still holds its key, so creating a new one would hit the unique index.
func (s settings) Put(ctx context.Context, key, value string) error {
	_, _, err := model.UpdateOrCreate[models.Setting](ctx, db.Values{"key": key}, db.Values{"value": value, "deleted_at": nil})

	return err
}

func (s settings) HasTrashedKey(ctx context.Context, key string) (bool, error) {
	return model.Query[models.Setting]().WhereNotNull("deleted_at").WhereEq("key", key).Exists(ctx)
}

func searchSettings(q *model.Builder[models.Setting], value string) *model.Builder[models.Setting] {
	return q.WhereGroup(func(q *model.Builder[models.Setting]) *model.Builder[models.Setting] {
		return q.WhereLike("key", "%"+value+"%", false).OrWhereLike("value", "%"+value+"%", false)
	})
}
