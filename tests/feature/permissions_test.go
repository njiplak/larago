package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/modules"
	"app/tests"
)

func TestPermissionsCanBeCreatedRenamedAndDeleted(t *testing.T) {
	client := tests.New(t)
	manager := permissionManager(t, client)

	client.ActingAs(&manager).Post("/setting/permissions", url.Values{"name": {"campaign.create"}}).
		AssertRedirect("/setting/permissions")
	campaign := permissionNamed(t, client, "campaign.create")
	path := fmt.Sprintf("/setting/permissions/%d", campaign.ID)

	client.ActingAs(&manager).Get(path+"/edit").AssertOK().AssertInertia("setting/permissions/Form").AssertProp("permission.name", "campaign.create")

	client.ActingAs(&manager).Put(path, url.Values{"name": {"campaign.publish"}}).AssertRedirect("/setting/permissions")
	client.AssertDatabaseHas("permissions", db.Values{"id": campaign.ID, "name": "campaign.publish"})

	client.ActingAs(&manager).Delete(path).AssertRedirect("/setting/permissions")
	client.AssertDatabaseMissing("permissions", db.Values{"id": campaign.ID})
}

func TestPermissionNamesFollowTheModuleActionFormat(t *testing.T) {
	client := tests.New(t)
	manager := permissionManager(t, client)

	client.ActingAs(&manager).From("/setting/permissions/create").
		Post("/setting/permissions", url.Values{"name": {"create campaigns"}}).
		AssertRedirectBackWithErrors("name")
}

func TestRouteGuardPermissionsCannotBeRenamedOrDeleted(t *testing.T) {
	client := tests.New(t)
	manager := permissionManager(t, client)
	guard := permissionNamed(t, client, "permission.view")
	path := fmt.Sprintf("/setting/permissions/%d", guard.ID)

	client.ActingAs(&manager).From(path+"/edit").
		Put(path, url.Values{"name": {"permission.peek"}}).
		AssertRedirectBackWithErrors("errors")
	client.ActingAs(&manager).From("/setting/permissions").Delete(path).AssertRedirectBackWithErrors("errors")
	client.ActingAs(&manager).From("/setting/permissions").
		Post("/setting/permissions/bulk-delete", url.Values{"ids[]": {strconv.FormatInt(guard.ID, 10)}}).
		AssertRedirectBackWithErrors("errors")

	client.AssertDatabaseHas("permissions", db.Values{"id": guard.ID, "name": "permission.view"})
}

func TestThePermissionsIndexMarksRouteGuards(t *testing.T) {
	client := tests.New(t)
	manager := permissionManager(t, client)

	client.ActingAs(&manager).Get("/setting/permissions").
		AssertOK().
		AssertInertia("setting/permissions/Index").
		AssertProp("guarded", modules.AllPermissions())
}

func permissionManager(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	user := client.Create(factories.User)
	assignRole(t, client, &user, "permission-manager", "permission.view", "permission.create", "permission.update", "permission.delete")

	return user
}
