package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheProfileSettingsPageIsForSignedInUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/settings/profile").AssertRedirect("/login")
	client.ActingAs(&user).Get("/settings/profile").AssertOK().AssertInertia("settings/Profile")
}

func TestUpdatingTheProfileNeedsANameAndAnUnusedEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Patch("/settings/profile", url.Values{"name": {""}, "email": {other.Email}}).
		AssertRedirectBackWithErrors("name", "email")
}

func TestUpdatingTheProfileSavesItAndLogsTheChange(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Patch("/settings/profile", url.Values{"name": {"Taylor Otwell"}, "email": {user.Email}}).
		AssertRedirectBackWithoutErrors()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Taylor Otwell"})
	client.AssertDatabaseHas("activity_log", db.Values{
		"event":        "updated",
		"subject_type": "user",
		"subject_id":   subjectKey(user.ID),
		"causer_id":    user.ID,
	})
}

func TestChangingTheEmailAsksForVerificationAgain(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Patch("/settings/profile", url.Values{"name": {user.Name}, "email": {"New@Example.com"}}).
		AssertRedirectBackWithoutErrors()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "new@example.com", "email_verified_at": nil})
	if sent := emails.Queued[auth.VerificationEmail](); len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
}

func TestUpdatingThePasswordNeedsTheCurrentOneAndAMatchingConfirmation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Put("/settings/password", url.Values{
			"current_password":      {"wrong-password"},
			"password":              {"new-password"},
			"password_confirmation": {"other-password"},
		}).
		AssertRedirectBackWithErrors("current_password", "password")
}

func TestUpdatingThePasswordStoresTheNewOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Put("/settings/password", url.Values{
			"current_password":      {"password"},
			"password":              {"brand-new-password"},
			"password_confirmation": {"brand-new-password"},
		}).
		AssertRedirectBackWithoutErrors()

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("brand-new-password", stored.Password) {
		t.Fatal("the password was not updated")
	}
	client.AssertDatabaseHas("activity_log", db.Values{"event": "password-changed", "subject_id": subjectKey(user.ID), "causer_id": user.ID})
}
