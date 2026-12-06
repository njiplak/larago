package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheUsersIndexFiltersByRoleAndHidesDeletedUsers(t *testing.T) {
	client := tests.New(t)
	manager := userManager(t, client)
	editor := client.Create(factories.User, func(u *models.User) { u.Name = "Edie Editor" })
	assignRole(t, client, &editor, "editor")
	gone := softDeletedUser(t, client)

	client.ActingAs(&manager).Get("/setting/users?filter[role]=editor").
		AssertOK().
		AssertInertia("setting/users/Index").
		AssertProp("users.items.0.name", "Edie Editor").
		AssertProp("users.items.0.roles.0.name", "editor").
		AssertPropMissing("users.items.1")

	client.ActingAs(&manager).Get("/setting/users?filter[trashed]=only").
		AssertOK().
		AssertProp("users.items.0.id", gone.ID).
		AssertPropMissing("users.items.1")
}

func TestStoringAUserHashesThePasswordAssignsTheRoleAndLogsIt(t *testing.T) {
	client := tests.New(t)
	manager := userManager(t, client)
	editor := roleWith(t, client, "editor")

	client.ActingAs(&manager).
		Post("/setting/users", url.Values{
			"name":     {"New Person"},
			"email":    {"New@Example.com"},
			"password": {"secret-password"},
			"role":     {strconv.FormatInt(editor.ID, 10)},
		}).
		AssertRedirect("/setting/users")

	created, err := model.Query[models.User]().WhereEq("email", "new@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("secret-password", created.Password) {
		t.Fatal("the password was not hashed and stored")
	}
	client.AssertDatabaseHas("model_has_roles", db.Values{"role_id": editor.ID, "model_type": "user", "model_id": created.ID})
	client.AssertDatabaseHas("activity_log", db.Values{
		"event":        "created",
		"subject_type": "user",
		"subject_id":   subjectKey(created.ID),
		"causer_id":    manager.ID,
	})
}

func TestANewUserCannotTakeADeletedUsersEmail(t *testing.T) {
	client := tests.New(t)
	manager := userManager(t, client)
	gone := softDeletedUser(t, client)

	client.ActingAs(&manager).From("/setting/users/create").
		Post("/setting/users", url.Values{"name": {"Copycat"}, "email": {gone.Email}, "password": {"secret-password"}}).
		AssertRedirectBackWithErrors("email")
}

func TestUpdatingAUserKeepsABlankPasswordAndSwapsTheRole(t *testing.T) {
	client := tests.New(t)
	manager := userManager(t, client)
	target := client.Create(factories.User)
	editor := assignRole(t, client, &target, "editor")
	author := roleWith(t, client, "author")

	client.ActingAs(&manager).
		Put(fmt.Sprintf("/setting/users/%d", target.ID), url.Values{
			"name":     {"Renamed"},
			"email":    {target.Email},
			"password": {""},
			"role":     {strconv.FormatInt(author.ID, 10)},
		}).
		AssertRedirect("/setting/users")

	stored, err := model.Find[models.User](client.Context(), target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Renamed" || !hash.Check("password", stored.Password) {
		t.Fatalf("got name %q; the blank password must leave the old one in place", stored.Name)
	}
	client.AssertDatabaseHas("model_has_roles", db.Values{"role_id": author.ID, "model_id": target.ID})
	client.AssertDatabaseMissing("model_has_roles", db.Values{"role_id": editor.ID, "model_id": target.ID})
	client.AssertDatabaseHas("activity_log", db.Values{"event": "updated", "subject_type": "user", "subject_id": subjectKey(target.ID)})
}

func TestDeletingAUserSoftDeletesThemAndRestoreBringsThemBack(t *testing.T) {
	client := tests.New(t)
	manager := userManager(t, client)
	target := client.Create(factories.User)
	path := fmt.Sprintf("/setting/users/%d", target.ID)

	client.ActingAs(&manager).Delete(path).AssertRedirect("/setting/users")
	client.AssertDatabaseMissing("users", db.Values{"id": target.ID, "deleted_at": nil})
	client.ActingAs(&manager).Get("/setting/users").AssertProp("users.items.0.id", manager.ID).AssertPropMissing("users.items.1")

	client.ActingAs(&manager).Post(path+"/restore", nil).AssertRedirect("/setting/users")
	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "deleted_at": nil})
	client.AssertDatabaseHas("activity_log", db.Values{"event": "restored", "subject_id": subjectKey(target.ID)})
}

func TestBulkDeletingUsersSoftDeletesEachOne(t *testing.T) {
	client := tests.New(t)
	manager := userManager(t, client)
	first := client.Create(factories.User)
	second := client.Create(factories.User)

	client.ActingAs(&manager).
		Post("/setting/users/bulk-delete", url.Values{"ids[]": {
			strconv.FormatInt(first.ID, 10),
			strconv.FormatInt(second.ID, 10),
		}}).
		AssertRedirect("/setting/users")

	client.AssertDatabaseMissing("users", db.Values{"id": first.ID, "deleted_at": nil})
	client.AssertDatabaseMissing("users", db.Values{"id": second.ID, "deleted_at": nil})
}

func TestUsersCannotDeleteThemselvesFromTheScreen(t *testing.T) {
	client := tests.New(t)
	manager := userManager(t, client)

	client.ActingAs(&manager).From("/setting/users").
		Delete(fmt.Sprintf("/setting/users/%d", manager.ID)).
		AssertRedirectBackWithErrors("errors")

	client.AssertDatabaseHas("users", db.Values{"id": manager.ID, "deleted_at": nil})
}

func TestTheLastSuperAdminCannotLoseTheRole(t *testing.T) {
	client := tests.New(t)
	manager := userManager(t, client)
	admin := client.Create(factories.User)
	superAdmin := assignRole(t, client, &admin, models.SuperAdmin)

	client.ActingAs(&manager).From(fmt.Sprintf("/setting/users/%d/edit", admin.ID)).
		Put(fmt.Sprintf("/setting/users/%d", admin.ID), url.Values{"name": {admin.Name}, "email": {admin.Email}}).
		AssertRedirectBackWithErrors("errors")

	client.AssertDatabaseHas("model_has_roles", db.Values{"role_id": superAdmin.ID, "model_id": admin.ID})
}

func userManager(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	user := client.Create(factories.User)
	assignRole(t, client, &user, "user-manager", "user.view", "user.create", "user.update", "user.delete")

	return user
}

func softDeletedUser(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	user := client.Create(factories.User)
	if err := model.Update(client.Context(), &user, db.Values{"deleted_at": date.Now(client.Context())}); err != nil {
		t.Fatal(err)
	}

	return user
}
