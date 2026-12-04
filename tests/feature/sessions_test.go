package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("auth/Login")
}

func TestLoggedInUsersSkipTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}

func TestLoggingInNeedsAValidEmailAndAPassword(t *testing.T) {
	client := tests.New(t)

	client.From("/login").
		Post("/login", url.Values{"email": {"not-an-email"}}).
		AssertRedirectBackWithErrors("email", "password").
		AssertSessionHasInput("email", "not-an-email")
}

func TestLoggingInRedirectsToTheDashboard(t *testing.T) {
	client := tests.New(t)

	client.Post("/login", url.Values{"email": {"taylor@example.com"}, "password": {"password"}}).
		AssertRedirect("/dashboard")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).AssertRedirect("/")
}

func TestGuestsCannotLogOut(t *testing.T) {
	client := tests.New(t)

	client.Post("/logout", nil).AssertRedirect("/login")
}
