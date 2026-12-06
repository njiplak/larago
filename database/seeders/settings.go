package seeders

import (
	"context"

	"go.laravel.com/config"

	"app/models"
	"app/services"
)

func settings(ctx context.Context) error {
	defaults := []models.Setting{
		{Key: "app_name", Value: new(config.From(ctx).App.Name), Type: models.SettingText, Public: true},
		{Key: "app_version", Value: new("1.0.0"), Type: models.SettingText, Public: true},
	}

	for _, setting := range defaults {
		if err := services.From(ctx).Settings.Put(ctx, setting); err != nil {
			return err
		}
	}

	return nil
}
