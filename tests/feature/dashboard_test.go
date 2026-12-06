package feature_test

import (
	"testing"
	"time"

	"app/database/factories"
	"app/handlers/dashboard"
	"app/models"
	"app/services"
	"app/tests"
)

func TestTheDashboardIsForSignedInUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/dashboard").AssertRedirect("/login")
	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func TestTheDashboardShowsNothingTheUserMayNotView(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("stats", []dashboard.Stat{}).
		AssertPropMissing("activities")
}

func TestTheDashboardCountsUsersAndRecentChanges(t *testing.T) {
	client := tests.New(t)
	viewer := client.Create(factories.User)
	assignRole(t, client, &viewer, "auditor", "user.view", "activity.view")
	client.CreateMany(2, factories.User)

	settings := services.From(client.Context()).Settings
	if err := settings.Create(client.Context(), &models.Setting{Key: "old"}); err != nil {
		t.Fatal(err)
	}
	client.Travel(8 * 24 * time.Hour)
	if err := settings.Create(client.Context(), &models.Setting{Key: "new"}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&viewer).Get("/dashboard").
		AssertProp("stats", []dashboard.Stat{
			{Title: "Active users", Value: 3, Href: "/setting/users"},
			{Title: "Changes in the last 7 days", Value: 1, Href: "/setting/activities"},
		}).
		AssertProp("activities.0.properties.attributes.key", "new").
		AssertProp("activities.1.properties.attributes.key", "old")
}
