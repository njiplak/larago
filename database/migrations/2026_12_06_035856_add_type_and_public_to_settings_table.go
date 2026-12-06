package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTypeAndPublicToSettingsTable(ctx context.Context) error {
	return schema.Alter(ctx, "settings", func(table *schema.Blueprint) {
		table.String("type").Default("text")
		table.Boolean("public").Default(false)
	})
}
