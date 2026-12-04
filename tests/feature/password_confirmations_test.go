package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheConfirmPasswordPageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/confirm-password").AssertOK().AssertInertia("auth/ConfirmPassword")
}

func TestConfirmingNeedsTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		From("/confirm-password").
		Post("/confirm-password", url.Values{"password": {"wrong-password"}}).
		AssertRedirectBackWithErrors("password")
}

func TestConfirmingThePasswordRedirectsToTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/confirm-password", url.Values{"password": {"password"}}).
		AssertRedirect("/dashboard")
}
