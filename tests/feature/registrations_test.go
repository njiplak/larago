package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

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

func TestRegisteringCreatesTheUserLogsThemInAndSendsAVerificationLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"name":                  {"Taylor"},
		"email":                 {"taylor@example.com"},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
	}).
		AssertRedirect("/dashboard").
		AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "taylor@example.com", "email_verified_at": nil})
	client.AssertDatabaseHas("activity_log", db.Values{"event": "created", "subject_type": "user"})
	if sent := emails.Queued[auth.VerificationEmail](); len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
}
