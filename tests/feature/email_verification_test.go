package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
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

func TestVerifiedUsersSkipTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/email/verify").AssertRedirect("/dashboard")
}

func TestUsersCanVerifyTheirEmailWithTheEmailedLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).
		From("/email/verify").
		Post("/email/verification-notification", nil).
		AssertRedirectBackWithoutErrors()

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/dashboard")

	verified, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if verified.EmailVerifiedAt == nil {
		t.Fatal("email_verified_at is still empty")
	}
}

func TestATamperedVerificationLinkGoesBackToTheNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/email/verify/1/abc123").AssertRedirect("/email/verify")
}
