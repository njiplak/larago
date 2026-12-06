package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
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

func TestUsersCanLogInAndReachTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK()
}

func TestLoggingInWithTheWrongPasswordFails(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").
		Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestDeletedUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	if err := model.Update(client.Context(), &user, db.Values{"deleted_at": date.Now(client.Context())}); err != nil {
		t.Fatal(err)
	}

	client.From("/login").
		Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestSignInsSignOutsAndFailedLoginsAreLogged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").
		Post("/login", url.Values{"email": {"nobody@example.com"}, "password": {"password"}}).
		AssertRedirectBackWithErrors("email")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)
	client.Post("/logout", nil).AssertGuest()

	failed, err := model.Query[models.Activity]().WhereEq("event", "login-failed").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if failed.SubjectID != nil || failed.Properties.V["email"] != "nobody@example.com" {
		t.Fatalf("logged subject %v and properties %v, want no subject and the email tried", failed.SubjectID, failed.Properties.V)
	}
	client.AssertDatabaseHas("activity_log", db.Values{"event": "login", "subject_id": subjectKey(user.ID), "causer_id": user.ID})
	client.AssertDatabaseHas("activity_log", db.Values{"event": "logout", "subject_id": subjectKey(user.ID), "causer_id": user.ID})
}

func TestGuestsCannotLogOut(t *testing.T) {
	client := tests.New(t)

	client.Post("/logout", nil).AssertRedirect("/login")
}
