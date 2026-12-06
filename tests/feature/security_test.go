package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheSecurityPageListsTheUsersOwnSessions(t *testing.T) {
	client := databaseSessionClient(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	logIn(t, client, &user)
	deviceSession(t, client, "phone-of-user", user.ID)
	deviceSession(t, client, "laptop-of-other", other.ID)

	client.Get("/settings/security").
		AssertInertia("settings/Security").
		AssertProp("sessionsAvailable", true).
		AssertProp("sessions.0.current", true).
		AssertProp("sessions.1.current", false).
		AssertProp("sessions.1.ip_address", "10.0.0.2").
		AssertPropMissing("sessions.2")
}

func TestSessionsAreUnlistedWithoutTheDatabaseDriver(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/settings/security").AssertRedirect("/login")
	client.ActingAs(&user).Get("/settings/security").
		AssertProp("sessionsAvailable", false).
		AssertProp("sessions", []any{})
}

func TestLoggingOutOtherDevicesNeedsThePasswordAndKeepsThisOne(t *testing.T) {
	client := databaseSessionClient(t)
	user := client.Create(factories.User)
	logIn(t, client, &user)
	deviceSession(t, client, "phone-of-user", user.ID)

	client.From("/settings/security").
		Post("/settings/sessions", deleting("wrong-password")).
		AssertRedirectBackWithErrors("password")
	client.AssertDatabaseHas("sessions", db.Values{"id": "phone-of-user"})

	client.From("/settings/security").
		Post("/settings/sessions", deleting("password")).
		AssertRedirectBackWithoutErrors()

	client.AssertDatabaseMissing("sessions", db.Values{"id": "phone-of-user"})
	client.AssertDatabaseCount("sessions", 1)
	client.AssertDatabaseHas("activity_log", db.Values{"event": "logout-other-devices", "subject_id": subjectKey(user.ID)})
	client.Get("/settings/security").AssertOK()
}

func TestUsersCanDeleteTheirOwnAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	logIn(t, client, &user)

	client.From("/settings/security").
		Post("/settings/account", deleting("wrong-password")).
		AssertRedirectBackWithErrors("password")

	client.Post("/settings/account", deleting("password")).AssertRedirect("/").AssertGuest()

	deleted, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.DeletedAt == nil {
		t.Fatal("the account was not deleted")
	}
	client.AssertDatabaseHas("activity_log", db.Values{"event": "deleted", "subject_id": subjectKey(user.ID), "causer_id": user.ID})
}

func TestTheLastSuperAdminCannotDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	assignRole(t, client, &admin, models.SuperAdmin)

	client.ActingAs(&admin).From("/settings/security").
		Post("/settings/account", deleting("password")).
		AssertRedirectBackWithErrors("errors")

	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "deleted_at": nil})
}

// deleting is a form that confirms with password and asks for DELETE through the _method field, since
// the test client's Delete sends no body.
func deleting(password string) url.Values {
	return url.Values{"_method": {"DELETE"}, "password": {password}}
}

func databaseSessionClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
}

// logIn signs user in through the login form, so the client holds a real session.
func logIn(t *testing.T, client *laraveltest.Client, user *models.User) {
	t.Helper()

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(user)
}

// deviceSession stores a session as another browser signed in as userID would leave it.
func deviceSession(t *testing.T, client *laraveltest.Client, id string, userID int64) {
	t.Helper()

	err := db.Table("sessions").Insert(client.Context(), db.Values{
		"id":            id,
		"user_id":       userID,
		"ip_address":    "10.0.0.2",
		"user_agent":    "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)",
		"payload":       "",
		"last_activity": client.Now().Add(-time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
}
