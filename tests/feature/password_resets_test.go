package feature_test

import (
	"net/url"
	"strings"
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

func TestTheForgotPasswordPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/forgot-password").AssertOK().AssertInertia("auth/ForgotPassword")
}

func TestRequestingAResetLinkNeedsAValidEmail(t *testing.T) {
	client := tests.New(t)

	client.From("/forgot-password").
		Post("/forgot-password", url.Values{"email": {"not-an-email"}}).
		AssertRedirectBackWithErrors("email")
}

func TestRequestingAResetLinkForAnUnknownEmailLooksTheSame(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.From("/forgot-password").
		Post("/forgot-password", url.Values{"email": {"nobody@example.com"}}).
		AssertRedirectBackWithoutErrors()

	if sent := emails.Queued[auth.ResetPasswordEmail](); len(sent) != 0 {
		t.Fatalf("queued %d reset emails for an unknown address", len(sent))
	}
}

func TestTheResetPasswordPageReceivesTheTokenAndEmail(t *testing.T) {
	client := tests.New(t)

	client.Get("/reset-password/abc123?email=taylor%40example.com").
		AssertOK().
		AssertInertia("auth/ResetPassword").
		AssertProp("token", "abc123").
		AssertProp("email", "taylor@example.com")
}

func TestResettingAPasswordNeedsAMatchingConfirmation(t *testing.T) {
	client := tests.New(t)

	client.From("/reset-password/abc123").
		Post("/reset-password", url.Values{
			"token":                 {"abc123"},
			"email":                 {"taylor@example.com"},
			"password":              {"new-password"},
			"password_confirmation": {"other-password"},
		}).
		AssertRedirectBackWithErrors("password")
}

func TestResettingAPasswordNeedsAValidToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/reset-password/forged").
		Post("/reset-password", url.Values{
			"token":                 {"forged"},
			"email":                 {user.Email},
			"password":              {"new-password"},
			"password_confirmation": {"new-password"},
		}).
		AssertRedirectBackWithErrors("email")
}

func TestUsersCanResetTheirPasswordWithTheEmailedLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.From("/forgot-password").
		Post("/forgot-password", url.Values{"email": {user.Email}}).
		AssertRedirectBackWithoutErrors()

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.Post("/reset-password", url.Values{
		"token":                 {strings.TrimPrefix(link.Path, "/reset-password/")},
		"email":                 {user.Email},
		"password":              {"brand-new-password"},
		"password_confirmation": {"brand-new-password"},
	}).AssertRedirect("/login")

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("brand-new-password", stored.Password) {
		t.Fatal("the password was not reset")
	}
	client.AssertDatabaseHas("activity_log", db.Values{"event": "password-reset", "subject_id": subjectKey(user.ID)})
}
