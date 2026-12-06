package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// changeActivityLogSubjectIdToString lets the log name subjects whose keys are UUIDs or ULIDs, not only
// auto-incrementing integers.
func changeActivityLogSubjectIdToString(ctx context.Context) error {
	return schema.Alter(ctx, "activity_log", func(table *schema.Blueprint) {
		table.String("subject_id").Nullable().Change().Using("subject_id::varchar")
	})
}
