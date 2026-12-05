package feature_test

import (
	"strconv"
	"strings"
	"testing"

	medialibrary "github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestUsersCanUploadAnAvatar(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "me.png", 200, 200)).
		AssertRedirect("/settings/profile")

	client.AssertDatabaseHas("media", db.Values{
		"owner_type":      "user",
		"owner_id":        strconv.FormatInt(user.ID, 10),
		"collection_name": "avatar",
		"mime_type":       "image/png",
	})
	avatar := avatarOf(t, client, &user)
	client.Disk("public").AssertExists(avatar.OriginalPath)

	thumb := avatar.GeneratedConversions["thumb"]
	if thumb == "" {
		t.Fatalf("the thumb conversion was not generated: %+v", avatar.GeneratedConversions)
	}
	client.Disk("public").AssertExists(thumb)

	if shared := client.ActingAs(&user).Get("/dashboard").AssertOK().Prop[string]("auth.avatar"); !strings.Contains(shared, "thumb") {
		t.Fatalf("auth.avatar is %q, want the thumb conversion's URL", shared)
	}
}

func TestUploadingAnotherAvatarReplacesTheFirst(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "first.png", 200, 200)).
		AssertRedirect("/settings/profile")
	first := avatarOf(t, client, &user)

	client.ActingAs(&user).From("/settings/profile").
		Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "second.png", 200, 200)).
		AssertRedirect("/settings/profile")

	client.AssertDatabaseCount("media", 1)
	client.AssertDatabaseHas("media", db.Values{"file_name": "second.png"})
	client.Disk("public").AssertMissing(first.OriginalPath)
}

func TestUsersCanRemoveTheirAvatar(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "me.png", 200, 200)).
		AssertRedirect("/settings/profile")
	avatar := avatarOf(t, client, &user)

	client.ActingAs(&user).From("/settings/profile").
		Delete("/settings/avatar").
		AssertRedirect("/settings/profile")

	client.AssertDatabaseCount("media", 0)
	client.Disk("public").AssertMissing(avatar.OriginalPath)
}

func TestAnAvatarMustBeAnImageFromASignedInUser(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Upload("/settings/avatar", nil, webtest.FakeFile("avatar", "notes.pdf", 10)).
		AssertRedirectBackWithErrors("avatar")

	client.Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "me.png", 200, 200)).
		AssertRedirect("/login")

	client.AssertDatabaseCount("media", 0)
}

func avatarOf(t *testing.T, client *laraveltest.Client, user *models.User) medialibrary.Media {
	t.Helper()

	owner, err := medialibrary.OwnerOf(user)
	if err != nil {
		t.Fatal(err)
	}

	avatar, err := services.From(client.Context()).Media.First(client.Context(), owner, "avatar")
	if err != nil {
		t.Fatal(err)
	}

	return avatar
}
