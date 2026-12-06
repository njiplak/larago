package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestCreatingATokenShowsItsSecretOnceAndStoresOnlyItsHash(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	assignRole(t, client, &user, "auditor", "user.view")

	client.Get("/settings/api-tokens").AssertRedirect("/login")
	created := client.ActingAs(&user).
		Post("/settings/api-tokens", url.Values{"name": {"CI"}, "abilities[]": {"user.view"}}).
		AssertRedirect("/settings/api-tokens")
	plain := created.Flash[string]("token")

	client.AssertDatabaseHas("personal_access_tokens", db.Values{"user_id": user.ID, "name": "CI"})
	client.AssertDatabaseMissing("personal_access_tokens", db.Values{"token": plain})
	client.WithToken(plain).GetJSON("/api/user").AssertOK().AssertJSONPath("user.email", user.Email)

	client.ActingAs(&user).Get("/settings/api-tokens").
		AssertInertia("settings/ApiTokens").
		AssertProp("tokens.0.name", "CI").
		AssertProp("tokens.0.abilities", []string{"user.view"}).
		AssertFlashMissing("token")
}

func TestATokenCanHoldOnlyPermissionsItsUserHolds(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	assignRole(t, client, &user, "auditor", "user.view")

	client.ActingAs(&user).From("/settings/api-tokens").
		Post("/settings/api-tokens", url.Values{"name": {"Sneaky"}, "abilities[]": {"user.delete"}}).
		AssertRedirectBackWithErrors("abilities.0")
	client.AssertDatabaseCount("personal_access_tokens", 0)
}

func TestTheAPINeedsAValidTokenOfAnActiveUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	plain := issueToken(t, client, &user)

	client.GetJSON("/api/user").AssertUnauthorized()
	client.WithToken("not-a-token").GetJSON("/api/user").AssertUnauthorized()
	client.WithToken(plain).GetJSON("/api/user").AssertOK().AssertJSONPath("abilities", []string{"user.view"})

	if err := model.Update(client.Context(), &user, db.Values{"deleted_at": date.Now(client.Context())}); err != nil {
		t.Fatal(err)
	}
	client.WithToken(plain).GetJSON("/api/user").AssertUnauthorized()
}

func TestATokenIsLimitedToItsAbilitiesAndItsUsersPermissions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	assignRole(t, client, &user, "auditor", "user.view")
	ctx := client.Context()
	tokens := services.From(ctx).Tokens

	scoped, err := tokens.Issue(ctx, &user, "scoped", []string{"user.view"})
	if err != nil {
		t.Fatal(err)
	}
	bare, err := tokens.Issue(ctx, &user, "bare", []string{})
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(scoped).GetJSON("/api/users").AssertOK().AssertJSONPath("items.0.email", user.Email)
	client.WithToken(bare).GetJSON("/api/users").AssertForbidden()

	roleWith(t, client, "auditor")
	client.WithToken(scoped).GetJSON("/api/users").AssertForbidden()
}

func TestUsingATokenRecordsWhenItWasLastUsed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	plain := issueToken(t, client, &user)

	client.WithToken(plain).GetJSON("/api/user").AssertOK()

	token, err := model.Query[models.PersonalAccessToken]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if token.LastUsedAt == nil {
		t.Fatal("the token's last_used_at was not set")
	}
}

func TestUsersRevokeOnlyTheirOwnTokens(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	plain := issueToken(t, client, &user)
	issueToken(t, client, &other)
	mine := tokenOf(t, client, &user)
	theirs := tokenOf(t, client, &other)

	client.ActingAs(&user).Delete(fmt.Sprintf("/settings/api-tokens/%d", theirs.ID)).AssertNotFound()
	client.ActingAs(&user).Delete(fmt.Sprintf("/settings/api-tokens/%d", mine.ID)).AssertRedirect("/settings/api-tokens")

	client.AssertModelExists(&theirs)
	client.AssertModelMissing(&mine)
	client.WithToken(plain).GetJSON("/api/user").AssertUnauthorized()
	client.AssertDatabaseHas("activity_log", db.Values{"event": "deleted", "subject_type": "personal_access_token", "causer_id": user.ID})
}

func issueToken(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()

	plain, err := services.From(client.Context()).Tokens.Issue(client.Context(), user, "test", []string{"user.view"})
	if err != nil {
		t.Fatal(err)
	}

	return plain
}

func tokenOf(t *testing.T, client *laraveltest.Client, user *models.User) models.PersonalAccessToken {
	t.Helper()

	token, err := model.Query[models.PersonalAccessToken]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return token
}
