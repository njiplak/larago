package seeders

import (
	"context"

	"go.laravel.com/config"

	"app/services"
)

func settings(ctx context.Context) error {
	defaults := []struct{ key, value string }{
		{"app_name", config.From(ctx).App.Name},
		{"app_version", "1.0.0"},
	}

	for _, setting := range defaults {
		if err := services.From(ctx).Settings.Put(ctx, setting.key, setting.value); err != nil {
			return err
		}
	}

	return nil
}
