package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/services"
	"app/tests"
)

func TestPruningDeletesOnlyActivityOlderThanTheGivenDays(t *testing.T) {
	client := tests.New(t)
	settings := services.From(client.Context()).Settings

	stale := models.Setting{Key: "stale"}
	if err := settings.Create(client.Context(), &stale); err != nil {
		t.Fatal(err)
	}
	client.Travel(31 * 24 * time.Hour)
	fresh := models.Setting{Key: "fresh"}
	if err := settings.Create(client.Context(), &fresh); err != nil {
		t.Fatal(err)
	}

	client.Command("activity:prune --days=30").
		AssertSuccessful().
		AssertErrorOutputContains("Deleted 1 activity entries older than 30 days.")

	client.AssertDatabaseMissing("activity_log", db.Values{"subject_id": subjectKey(stale.ID)})
	client.AssertDatabaseHas("activity_log", db.Values{"subject_id": subjectKey(fresh.ID)})
}

func TestPruningNeedsAtLeastOneDay(t *testing.T) {
	client := tests.New(t)

	client.Command("activity:prune --days=0").AssertFailed().AssertErrorOutputContains("--days must be at least 1")
}
