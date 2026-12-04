package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestTheProfileSettingsPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/settings/profile").AssertOK().AssertInertia("settings/Profile")
}

func TestUpdatingTheProfileNeedsANameAndValidEmail(t *testing.T) {
	client := tests.New(t)

	client.From("/settings/profile").
		Patch("/settings/profile", url.Values{"name": {""}, "email": {"not-an-email"}}).
		AssertRedirectBackWithErrors("name", "email")
}

func TestUpdatingTheProfileGoesBackToSettings(t *testing.T) {
	client := tests.New(t)

	client.From("/settings/profile").
		Patch("/settings/profile", url.Values{"name": {"Taylor"}, "email": {"taylor@example.com"}}).
		AssertRedirectBackWithoutErrors()
}

func TestUpdatingThePasswordNeedsAMatchingConfirmation(t *testing.T) {
	client := tests.New(t)

	client.From("/settings/profile").
		Put("/settings/password", url.Values{
			"current_password":      {""},
			"password":              {"new-password"},
			"password_confirmation": {"other-password"},
		}).
		AssertRedirectBackWithErrors("current_password", "password")
}

func TestUpdatingThePasswordGoesBackToSettings(t *testing.T) {
	client := tests.New(t)

	client.From("/settings/profile").
		Put("/settings/password", url.Values{
			"current_password":      {"password"},
			"password":              {"new-password"},
			"password_confirmation": {"new-password"},
		}).
		AssertRedirectBackWithoutErrors()
}
