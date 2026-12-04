package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToLogInBeforeVerifying(t *testing.T) {
	client := tests.New(t)

	client.Get("/email/verify").AssertRedirect("/login")
}

func TestTheVerificationNoticeShowsTheUsersEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).
		Get("/email/verify").
		AssertOK().
		AssertInertia("auth/VerifyEmail").
		AssertProp("email", user.Email)
}

func TestUsersCanAskForANewVerificationLink(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).
		From("/email/verify").
		Post("/email/verification-notification", nil).
		AssertRedirectBackWithoutErrors()
}

func TestOpeningAVerificationLinkRedirectsToTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/email/verify/1/abc123").AssertRedirect("/dashboard")
}
