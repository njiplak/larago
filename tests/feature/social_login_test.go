package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"

	"app/database/factories"
	"app/models"
	"app/notifications"
	"app/tests"
)

func TestSocialLoginIsOffUntilAProviderIsConfigured(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertProp("features.social", []string{})
	client.Get("/auth/google/redirect").AssertNotFound()

	configured := socialClient(t)
	configured.Get("/login").AssertProp("features.social", []string{"google"})
}

func TestPeopleCanSignUpWithAProvider(t *testing.T) {
	client := socialClient(t)
	sent := notificationtest.New(client)
	admin := client.Create(factories.User)
	assignRole(t, client, &admin, models.SuperAdmin)
	google := client.FakeSocial(social.Google, googleProfile("pat@example.com", true))

	google.Get("/auth/google/redirect").AssertRedirect("https://social.fake/google/authorize")
	google.Get("/auth/google/callback").AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertOK()
	client.AssertDatabaseHas("users", db.Values{"email": "pat@example.com", "provider": "google", "provider_id": "google-123"})
	user := userWithEmail(t, client, "pat@example.com")
	if user.EmailVerifiedAt == nil {
		t.Fatal("the provider verified the email, but the user isn't marked verified")
	}
	sent.AssertSentTo(&admin, func(n notificationtest.Sent[notifications.UserRegistered]) bool {
		return n.Notification.User.Email == "pat@example.com"
	})
}

func TestReturningUsersAreFoundByTheirProviderAccount(t *testing.T) {
	client := socialClient(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "old@example.com"
		u.Provider = new(social.Google)
		u.ProviderID = new("google-123")
	})

	client.FakeSocial(social.Google, googleProfile("changed@example.com", true)).
		Get("/auth/google/callback").
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestAVerifiedProviderEmailLinksTheExistingAccount(t *testing.T) {
	client := socialClient(t)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "pat@example.com" })

	client.FakeSocial(social.Google, googleProfile("pat@example.com", true)).
		Get("/auth/google/callback").
		AssertAuthenticatedAs(&user)

	linked := userWithEmail(t, client, "pat@example.com")
	if linked.ProviderID == nil || *linked.ProviderID != "google-123" || !hash.Check("password", linked.Password) {
		t.Fatal("the account wasn't linked, or its password changed although its email was verified")
	}
}

func TestLinkingAnUnverifiedAccountReplacesItsPassword(t *testing.T) {
	client := socialClient(t)
	client.Create(factories.User.State(factories.Unverified), func(u *models.User) { u.Email = "pat@example.com" })

	client.FakeSocial(social.Google, googleProfile("pat@example.com", true)).Get("/auth/google/callback").AssertRedirect("/dashboard")

	linked := userWithEmail(t, client, "pat@example.com")
	if hash.Check("password", linked.Password) || linked.EmailVerifiedAt == nil {
		t.Fatal("whoever set the unverified account's password could still use it")
	}
}

func TestProviderLoginsRefuseWhatTheyCannotTrust(t *testing.T) {
	client := socialClient(t)

	client.FakeSocial(social.Google, googleProfile("pat@example.com", false)).
		Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertGuest()
	client.AssertDatabaseMissing("users", db.Values{"email": "pat@example.com"})

	deleted := client.Create(factories.User, func(u *models.User) { u.Email = "gone@example.com" })
	if err := model.Update(client.Context(), &deleted, db.Values{"deleted_at": date.Now(client.Context())}); err != nil {
		t.Fatal(err)
	}
	client.FakeSocial(social.Google, googleProfile("gone@example.com", true)).
		Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertGuest()

	client.FakeSocialDenied(social.Google).Get("/auth/google/callback").AssertRedirect("/login")
}

func TestClosedSignUpStillLinksExistingAccounts(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"AUTH_REGISTRATION":    "closed",
		"GOOGLE_CLIENT_ID":     "client-id",
		"GOOGLE_CLIENT_SECRET": "client-secret",
	}))
	user := client.Create(factories.User, func(u *models.User) { u.Email = "pat@example.com" })

	client.FakeSocial(social.Google, googleProfile("sam@example.com", true)).
		Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertGuest()
	client.AssertDatabaseMissing("users", db.Values{"email": "sam@example.com"})

	client.FakeSocial(social.Google, googleProfile("pat@example.com", true)).
		Get("/auth/google/callback").
		AssertAuthenticatedAs(&user)
}

func TestProviderLoginsStillAskForTheSecondFactor(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"AUTH_TWO_FACTOR":      "true",
		"GOOGLE_CLIENT_ID":     "client-id",
		"GOOGLE_CLIENT_SECRET": "client-secret",
	}))
	user := enrolledUser(t, client)

	client.FakeSocial(social.Google, googleProfile(user.Email, true)).
		Get("/auth/google/callback").
		AssertRedirect("/two-factor-challenge").
		AssertGuest()
}

func socialClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{"GOOGLE_CLIENT_ID": "client-id", "GOOGLE_CLIENT_SECRET": "client-secret"}))
}

func googleProfile(email string, verified bool) *social.Profile {
	return &social.Profile{ID: "google-123", Name: "Pat", Email: email, EmailVerified: verified}
}

func userWithEmail(t *testing.T, client *laraveltest.Client, email string) models.User {
	t.Helper()

	user, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return user
}
