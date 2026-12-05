package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createActivityLogTable(ctx context.Context) error {
	return schema.Create(ctx, "activity_log", func(table *schema.Blueprint) {
		table.ID()
		table.Text("description")
		table.NullableMorphs("subject")
		table.String("event").Nullable()
		table.NullableMorphs("causer")
		table.JSON("properties").Nullable()
		table.Timestamps()
	})
}
