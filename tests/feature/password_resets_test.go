package feature_test

import (
	"net/url"
	"testing"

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

func TestRequestingAResetLinkGoesBackToTheForm(t *testing.T) {
	client := tests.New(t)

	client.From("/forgot-password").
		Post("/forgot-password", url.Values{"email": {"taylor@example.com"}}).
		AssertRedirectBackWithoutErrors()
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

func TestResettingAPasswordRedirectsToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Post("/reset-password", url.Values{
		"token":                 {"abc123"},
		"email":                 {"taylor@example.com"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login")
}
