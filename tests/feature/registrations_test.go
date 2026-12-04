package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheRegistrationPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK().AssertInertia("auth/Register")
}

func TestRegisteringNeedsValidDetails(t *testing.T) {
	client := tests.New(t)

	client.From("/register").
		Post("/register", url.Values{
			"name":                  {""},
			"email":                 {"not-an-email"},
			"password":              {"short"},
			"password_confirmation": {"different"},
		}).
		AssertRedirectBackWithErrors("name", "email", "password")
}

func TestRegisteringNeedsAnUnusedEmail(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "taylor@example.com" })

	client.From("/register").
		Post("/register", url.Values{
			"name":                  {"Taylor"},
			"email":                 {"Taylor@Example.com"},
			"password":              {"secret-password"},
			"password_confirmation": {"secret-password"},
		}).
		AssertRedirectBackWithErrors("email")
}

func TestRegisteringRedirectsToTheDashboard(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Taylor"},
		"email":                 {"taylor@example.com"},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
	}).AssertRedirect("/dashboard")
}
