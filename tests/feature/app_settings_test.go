package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestTheSettingsIndexSearchesAndHidesDeletedSettings(t *testing.T) {
	client := tests.New(t)
	manager := settingsManager(t, client)
	createSetting(t, client, "app_name", "Larago")
	createSetting(t, client, "app_version", "1.0.0")
	gone := createSetting(t, client, "retired_flag", "on")
	if err := services.From(client.Context()).Settings.Delete(client.Context(), gone.ID); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&manager).Get("/setting/settings?filter[search]=version").
		AssertOK().
		AssertInertia("setting/settings/Index").
		AssertProp("settings.items.0.key", "app_version").
		AssertPropMissing("settings.items.1")

	client.ActingAs(&manager).Get("/setting/settings?filter[trashed]=only").
		AssertOK().
		AssertProp("settings.items.0.key", "retired_flag").
		AssertPropMissing("settings.items.1")
}

func TestStoringASettingLogsItAndKeepsAnEmptyValueUnset(t *testing.T) {
	client := tests.New(t)
	manager := settingsManager(t, client)

	client.ActingAs(&manager).Post("/setting/settings", url.Values{"key": {"support_email"}, "type": {"text"}, "value": {"help@example.com"}}).
		AssertRedirect("/setting/settings")
	client.ActingAs(&manager).Post("/setting/settings", url.Values{"key": {"banner"}, "type": {"text"}, "value": {""}}).
		AssertRedirect("/setting/settings")

	client.AssertDatabaseHas("settings", db.Values{"key": "support_email", "value": "help@example.com"})
	client.AssertDatabaseHas("settings", db.Values{"key": "banner", "value": nil})
	client.AssertDatabaseHas("activity_log", db.Values{"event": "created", "subject_type": "setting", "causer_id": manager.ID})
}

func TestAKeyHeldByADeletedSettingAsksForARestore(t *testing.T) {
	client := tests.New(t)
	manager := settingsManager(t, client)
	gone := createSetting(t, client, "old_key", "x")
	if err := services.From(client.Context()).Settings.Delete(client.Context(), gone.ID); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&manager).From("/setting/settings/create").
		Post("/setting/settings", url.Values{"key": {"old_key"}, "type": {"text"}, "value": {"y"}}).
		AssertRedirectBackWithErrors("key").
		AssertProp("errors.key", "That key belongs to a deleted setting. Restore it, or use a different key.")
}

func TestUpdatingDeletingAndRestoringASetting(t *testing.T) {
	client := tests.New(t)
	manager := settingsManager(t, client)
	setting := createSetting(t, client, "app_name", "Larago")
	path := fmt.Sprintf("/setting/settings/%d", setting.ID)

	client.ActingAs(&manager).Get(path+"/edit").AssertOK().AssertInertia("setting/settings/Form").AssertProp("setting.key", "app_name")

	client.ActingAs(&manager).Put(path, url.Values{"key": {"app_name"}, "type": {"text"}, "value": {"Larago Pro"}}).AssertRedirect("/setting/settings")
	client.AssertDatabaseHas("settings", db.Values{"id": setting.ID, "value": "Larago Pro"})

	client.ActingAs(&manager).Delete(path).AssertRedirect("/setting/settings")
	client.AssertDatabaseMissing("settings", db.Values{"id": setting.ID, "deleted_at": nil})

	client.ActingAs(&manager).Post(path+"/restore", nil).AssertRedirect("/setting/settings")
	client.AssertDatabaseHas("settings", db.Values{"id": setting.ID, "deleted_at": nil})
	client.AssertDatabaseHas("activity_log", db.Values{"event": "restored", "subject_type": "setting", "subject_id": subjectKey(setting.ID)})
}

func TestBulkDeletingSettings(t *testing.T) {
	client := tests.New(t)
	manager := settingsManager(t, client)
	first := createSetting(t, client, "first", "1")
	second := createSetting(t, client, "second", "2")

	client.ActingAs(&manager).
		Post("/setting/settings/bulk-delete", url.Values{"ids[]": {
			strconv.FormatInt(first.ID, 10),
			strconv.FormatInt(second.ID, 10),
		}}).
		AssertRedirect("/setting/settings")

	client.AssertDatabaseMissing("settings", db.Values{"id": first.ID, "deleted_at": nil})
	client.AssertDatabaseMissing("settings", db.Values{"id": second.ID, "deleted_at": nil})
}

func TestEachSettingsRouteNeedsItsOwnPermission(t *testing.T) {
	client := tests.New(t)
	viewer := client.Create(factories.User)
	assignRole(t, client, &viewer, "settings-viewer", "setting.view")
	setting := createSetting(t, client, "app_name", "Larago")
	path := fmt.Sprintf("/setting/settings/%d", setting.ID)

	client.ActingAs(&viewer).Get("/setting/settings").AssertOK()
	client.ActingAs(&viewer).Post("/setting/settings", url.Values{"key": {"sneaky"}}).AssertForbidden()
	client.ActingAs(&viewer).Put(path, url.Values{"key": {"app_name"}, "value": {"Hacked"}}).AssertForbidden()
	client.ActingAs(&viewer).Delete(path).AssertForbidden()
	client.ActingAs(&viewer).Post(path+"/restore", nil).AssertForbidden()

	client.AssertDatabaseHas("settings", db.Values{"id": setting.ID, "value": "Larago", "deleted_at": nil})
}

func TestValueReadsTheSettingOrFallsBack(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	settings := services.From(ctx).Settings
	createSetting(t, client, "app_name", "Larago")
	unset := models.Setting{Key: "banner"}
	if err := settings.Create(ctx, &unset); err != nil {
		t.Fatal(err)
	}
	gone := createSetting(t, client, "retired_flag", "on")
	if err := settings.Delete(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}

	for key, want := range map[string]string{
		"app_name":     "Larago",
		"banner":       "fallback",
		"retired_flag": "fallback",
		"missing":      "fallback",
	} {
		got, err := settings.Value(ctx, key, "fallback")
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Value(%q) = %q, want %q", key, got, want)
		}
	}
}

func TestTheSettingsSeederIsRepeatableAndRestoresDeletedDefaults(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Seed("settings")
	client.AssertDatabaseHas("settings", db.Values{"key": "app_name", "value": config.From(ctx).App.Name})
	client.AssertDatabaseHas("settings", db.Values{"key": "app_version", "value": "1.0.0"})

	version := settingNamed(t, client, "app_version")
	if err := services.From(ctx).Settings.Delete(ctx, version.ID); err != nil {
		t.Fatal(err)
	}

	client.Seed("settings")
	client.AssertDatabaseCount("settings", 2)
	client.AssertDatabaseHas("settings", db.Values{"key": "app_version", "deleted_at": nil})
}

func TestSettingValuesMustMatchTheirType(t *testing.T) {
	client := tests.New(t)
	manager := settingsManager(t, client)

	for settingType, value := range map[string]string{"boolean": "yes", "number": "twelve", "json": "{broken"} {
		client.ActingAs(&manager).From("/setting/settings/create").
			Post("/setting/settings", url.Values{"key": {"bad_" + settingType}, "type": {settingType}, "value": {value}}).
			AssertRedirectBackWithErrors("value")
	}
	client.ActingAs(&manager).From("/setting/settings/create").
		Post("/setting/settings", url.Values{"key": {"odd"}, "type": {"color"}, "value": {"red"}}).
		AssertRedirectBackWithErrors("type")

	client.ActingAs(&manager).
		Post("/setting/settings", url.Values{"key": {"maintenance"}, "type": {"boolean"}, "value": {"true"}, "public": {"1"}}).
		AssertRedirect("/setting/settings")
	client.AssertDatabaseHas("settings", db.Values{"key": "maintenance", "type": "boolean", "value": "true", "public": true})
}

func TestPublicSettingsReachEveryPageDecodedAndAppNameRenamesTheApp(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	settings := services.From(ctx).Settings
	for _, setting := range []models.Setting{
		{Key: "app_name", Value: new("Acme"), Type: models.SettingText, Public: true},
		{Key: "maintenance", Value: new("true"), Type: models.SettingBoolean, Public: true},
		{Key: "limits", Value: new(`{"seats": 5}`), Type: models.SettingJSON, Public: true},
		{Key: "api_secret", Value: new("hunter2"), Type: models.SettingText},
	} {
		if err := settings.Create(ctx, &setting); err != nil {
			t.Fatal(err)
		}
	}

	viewer := settingsManager(t, client)
	client.ActingAs(&viewer).Get("/setting/settings").AssertTitle("App settings · Acme")
	client.Get("/login").
		AssertTitle("Log in · Acme").
		AssertProp("name", "Acme").
		AssertProp("settings", map[string]any{"app_name": "Acme", "maintenance": true, "limits": map[string]any{"seats": 5}})

	if on, err := settings.Bool(ctx, "maintenance", false); err != nil || !on {
		t.Fatalf("Bool(maintenance) = %v, %v; want true", on, err)
	}
	if on, err := settings.Bool(ctx, "api_secret", false); err != nil || on {
		t.Fatalf("Bool(api_secret) = %v, %v; want the fallback, false", on, err)
	}
}

func settingsManager(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	user := client.Create(factories.User)
	assignRole(t, client, &user, "settings-manager", "setting.view", "setting.create", "setting.update", "setting.delete")

	return user
}

func createSetting(t *testing.T, client *laraveltest.Client, key, value string) models.Setting {
	t.Helper()

	setting := models.Setting{Key: key, Value: &value}
	if err := services.From(client.Context()).Settings.Create(client.Context(), &setting); err != nil {
		t.Fatal(err)
	}

	return setting
}

func settingNamed(t *testing.T, client *laraveltest.Client, key string) models.Setting {
	t.Helper()

	setting, err := model.Query[models.Setting]().WhereEq("key", key).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return setting
}
