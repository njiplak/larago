package repositories

import (
	"cmp"
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type SettingRepository interface {
	Repository[models.Setting, int64]
	Value(ctx context.Context, key, fallback string) (string, error)
	Bool(ctx context.Context, key string, fallback bool) (bool, error)
	Public(ctx context.Context) (map[string]any, error)
	Put(ctx context.Context, setting models.Setting) error
	HasTrashedKey(ctx context.Context, key string) (bool, error)
}

type settings struct {
	CRUD[models.Setting, int64]
}

func NewSettings() SettingRepository {
	return settings{CRUD[models.Setting, int64]{
		Sorts:       []string{"id", "key", "value", "type", "public", "created_at", "updated_at"},
		SoftDeletes: true,
		Filters: map[string]Filter[models.Setting]{
			"key":    Partial[models.Setting]("key"),
			"value":  Partial[models.Setting]("value"),
			"type":   Exact[models.Setting]("type"),
			"search": searchSettings,
		},
	}}
}

// settingNamed reads each key at most once per request, however many places ask for it.
var settingNamed = laravel.OnceFor(func(ctx context.Context, key string) (*models.Setting, error) {
	setting, err := model.Query[models.Setting]().WhereNull("deleted_at").WhereEq("key", key).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &setting, err
})

// publicSettings reads the public settings at most once per request.
var publicSettings = laravel.Once(func(ctx context.Context) ([]models.Setting, error) {
	return model.Query[models.Setting]().WhereNull("deleted_at").WhereEq("public", true).OrderBy("key").Get(ctx)
})

// Value is the setting stored under key, or fallback when the key is missing, deleted, or empty.
func (s settings) Value(ctx context.Context, key, fallback string) (string, error) {
	setting, err := settingNamed(ctx, key)
	if err != nil || setting == nil || setting.Value == nil || *setting.Value == "" {
		return fallback, err
	}

	return *setting.Value, nil
}

// Bool is the boolean setting stored under key, or fallback when it's missing, empty, or not a boolean.
func (s settings) Bool(ctx context.Context, key string, fallback bool) (bool, error) {
	setting, err := settingNamed(ctx, key)
	if err != nil || setting == nil {
		return fallback, err
	}

	value, err := setting.Decoded()
	if enabled, ok := value.(bool); ok && err == nil {
		return enabled, nil
	}

	return fallback, nil
}

// Public is every public setting's decoded value by key, for the pages. A value that no longer decodes
// as its type is left out rather than breaking every page.
func (s settings) Public(ctx context.Context) (map[string]any, error) {
	public, err := publicSettings(ctx)
	if err != nil {
		return nil, err
	}

	values := map[string]any{}
	for _, setting := range public {
		if value, err := setting.Decoded(); err == nil {
			values[setting.Key] = value
		}
	}

	return values, nil
}

// Put stores a setting by its key for seeders, restoring it if someone deleted it: a soft-deleted row
// still holds its key, so creating a new one would hit the unique index.
func (s settings) Put(ctx context.Context, setting models.Setting) error {
	values := db.Values{"value": setting.Value, "type": cmp.Or(setting.Type, models.SettingText), "public": setting.Public, "deleted_at": nil}
	_, _, err := model.UpdateOrCreate[models.Setting](ctx, db.Values{"key": setting.Key}, values)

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
