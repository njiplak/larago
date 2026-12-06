package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/models"
	"app/notifications"
	"app/support/inbox"
	"app/tests"
)

func TestTheInboxChannelStoresMessagesInTheUsersInbox(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	if err := notification.Send(client.Context(), notifications.PasswordChanged{}, &user); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("notifications", db.Values{
		"user_id": user.ID,
		"type":    "password-changed",
		"title":   "Your password was changed",
		"url":     "/settings/security",
		"read_at": nil,
	})
}

func TestInboxMessagesNeedATitleAndAPathInTheApp(t *testing.T) {
	for _, message := range []inbox.Message{
		{URL: "/dashboard"},
		{Title: "Phishing", URL: "https://example.com/login"},
		{Title: "Phishing", URL: "//example.com/login"},
	} {
		if message.Validate() == nil {
			t.Errorf("%+v passed validation", message)
		}
	}
	if err := (inbox.Message{Title: "Welcome", URL: "/dashboard"}).Validate(); err != nil {
		t.Errorf("a valid message failed: %v", err)
	}
}

func TestSigningUpNotifiesTheSuperAdmins(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	admin := client.Create(factories.User)
	assignRole(t, client, &admin, models.SuperAdmin)

	client.Post("/register", signUp("Pat", "pat@example.com")).AssertRedirect("/dashboard")

	sent.AssertSentTo(&admin, func(n notificationtest.Sent[notifications.UserRegistered]) bool {
		return n.Notification.User.Email == "pat@example.com"
	})
}

func TestChangingOrResettingAPasswordNotifiesItsOwner(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Put("/settings/password", url.Values{
			"current_password":      {"password"},
			"password":              {"brand-new-password"},
			"password_confirmation": {"brand-new-password"},
		}).
		AssertRedirectBackWithoutErrors()

	sent.AssertSentTo(&user, func(n notificationtest.Sent[notifications.PasswordChanged]) bool {
		return n.Mail != nil
	})
}

func TestTheBellShowsTheUsersOwnNotifications(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	notify(t, client, &user, "First")
	notify(t, client, &user, "Second")
	notify(t, client, &other, "Not yours")

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("notifications.unread", 2).
		AssertProp("notifications.recent.0.title", "Second").
		AssertProp("notifications.recent.1.title", "First")
	client.Get("/").AssertProp("notifications.unread", 0)
}

func TestOpeningANotificationMarksItReadAndVisitsItsPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	mine := notify(t, client, &user, "Security alert")
	theirs := notify(t, client, &other, "Not yours")

	client.ActingAs(&user).Patch(fmt.Sprintf("/notifications/%d", mine.ID), nil).AssertRedirect("/settings/security")
	client.ActingAs(&user).Patch(fmt.Sprintf("/notifications/%d", theirs.ID), nil).AssertNotFound()

	client.AssertDatabaseMissing("notifications", db.Values{"id": mine.ID, "read_at": nil})
	client.AssertDatabaseHas("notifications", db.Values{"id": theirs.ID, "read_at": nil})
}

func TestMarkingEveryNotificationReadLeavesOtherUsersAlone(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	notify(t, client, &user, "First")
	notify(t, client, &user, "Second")
	theirs := notify(t, client, &other, "Not yours")

	client.ActingAs(&user).From("/notifications").Post("/notifications/read-all", nil).AssertRedirect("/notifications")

	client.AssertDatabaseMissing("notifications", db.Values{"user_id": user.ID, "read_at": nil})
	client.AssertDatabaseHas("notifications", db.Values{"id": theirs.ID, "read_at": nil})
}

func TestTheInboxPageListsOnlyTheUsersNotifications(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	read := notify(t, client, &user, "Old news")
	if _, err := model.Query[models.Notification]().WhereEq("id", read.ID).Update(client.Context(), db.Values{"read_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
	notify(t, client, &user, "Fresh")
	notify(t, client, &other, "Not yours")

	client.Get("/notifications").AssertRedirect("/login")
	client.ActingAs(&user).Get("/notifications").
		AssertInertia("notifications/Index").
		AssertProp("notifications.items.0.title", "Fresh").
		AssertProp("notifications.items.1.title", "Old news").
		AssertPropMissing("notifications.items.2")
	client.ActingAs(&user).Get("/notifications?filter[unread]=1").
		AssertProp("notifications.items.0.title", "Fresh").
		AssertPropMissing("notifications.items.1")
}

// notify puts a notification in user's inbox through the inbox channel.
func notify(t *testing.T, client *laraveltest.Client, user *models.User, title string) models.Notification {
	t.Helper()
	ctx := client.Context()

	if err := notification.Send(ctx, inboxNote{Title: title}, user); err != nil {
		t.Fatal(err)
	}

	latest, err := model.Query[models.Notification]().WhereEq("user_id", user.ID).Latest("id").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return latest
}

// inboxNote is a notification for tests, carrying only an inbox message.
type inboxNote struct {
	Title string
}

func (n inboxNote) Messages(*models.User) (notification.Messages, error) {
	return notification.Messages{Channels: []any{inbox.Message{Type: "test", Title: n.Title, URL: "/settings/security"}}}, nil
}
