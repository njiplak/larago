package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheRolesIndexFiltersSortsAndPagesFromTheQueryString(t *testing.T) {
	client := tests.New(t)
	user := roleManager(t, client)
	roleWith(t, client, "viewer")

	client.ActingAs(&user).Get("/setting/roles?filter[search]=manager&sort=-name&per_page=5").
		AssertOK().
		AssertInertia("setting/roles/Index").
		AssertProp("roles.items.0.name", "role-manager").
		AssertProp("roles.items.0.order_no", 1).
		AssertPropMissing("roles.items.1").
		AssertProp("roles.per_page", 5).
		AssertProp("roles.total_page", 1).
		AssertProp("query.filter.search", "manager").
		AssertProp("query.sort", "-name")
}

func TestTheRolesIndexRejectsFiltersOutsideTheAllowList(t *testing.T) {
	client := tests.New(t)
	user := roleManager(t, client)

	client.ActingAs(&user).Get("/setting/roles?filter[guard_name]=web").AssertBadRequest()
	client.ActingAs(&user).Get("/setting/roles?sort=password").AssertBadRequest()
}

func TestStoringARoleSyncsItsPermissions(t *testing.T) {
	client := tests.New(t)
	user := roleManager(t, client)
	view := permissionNamed(t, client, "role.view")

	client.ActingAs(&user).
		Post("/setting/roles", url.Values{"name": {"editor"}, "permissions[]": {strconv.FormatInt(view.ID, 10)}}).
		AssertRedirect("/setting/roles")

	editor, err := model.Query[models.Role]().WhereEq("name", "editor").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("role_has_permissions", db.Values{"role_id": editor.ID, "permission_id": view.ID})
}

func TestStoringARoleNeedsAUniqueNameAndKnownPermissions(t *testing.T) {
	client := tests.New(t)
	user := roleManager(t, client)

	client.ActingAs(&user).From("/setting/roles/create").
		Post("/setting/roles", url.Values{"name": {"role-manager"}, "permissions[]": {"999999"}}).
		AssertRedirectBackWithErrors("name", "permissions.0")
}

func TestTheRoleFormShowsTheRoleAndPermissionsGroupedByModule(t *testing.T) {
	client := tests.New(t)
	user := roleManager(t, client)
	writer := roleWith(t, client, "writer", "role.view")

	client.ActingAs(&user).Get(fmt.Sprintf("/setting/roles/%d/edit", writer.ID)).
		AssertOK().
		AssertInertia("setting/roles/Form").
		AssertProp("role.name", "writer").
		AssertProp("role.permissions.0.name", "role.view").
		AssertProp("permissions.0.module", "role").
		AssertProp("permissions.0.permissions.0.name", "role.view")

	client.ActingAs(&user).Get("/setting/roles/999999/edit").AssertNotFound()
	client.ActingAs(&user).Get("/setting/roles/abc/edit").AssertNotFound()
}

func TestUpdatingARoleRenamesItAndResyncsPermissions(t *testing.T) {
	client := tests.New(t)
	user := roleManager(t, client)
	writer := roleWith(t, client, "writer", "role.view")
	view := permissionNamed(t, client, "role.view")
	update := permissionNamed(t, client, "role.update")
	path := fmt.Sprintf("/setting/roles/%d", writer.ID)

	client.ActingAs(&user).From(path+"/edit").
		Put(path, url.Values{"name": {"writer"}, "permissions[]": {strconv.FormatInt(view.ID, 10)}}).
		AssertRedirect("/setting/roles")

	client.ActingAs(&user).
		Put(path, url.Values{"name": {"author"}, "permissions[]": {strconv.FormatInt(update.ID, 10)}}).
		AssertRedirect("/setting/roles")

	client.AssertDatabaseHas("roles", db.Values{"id": writer.ID, "name": "author"})
	client.AssertDatabaseHas("role_has_permissions", db.Values{"role_id": writer.ID, "permission_id": update.ID})
	client.AssertDatabaseMissing("role_has_permissions", db.Values{"role_id": writer.ID, "permission_id": view.ID})
}

func TestDestroyingRolesOneAtATimeAndInBulk(t *testing.T) {
	client := tests.New(t)
	user := roleManager(t, client)
	first := roleWith(t, client, "first")
	second := roleWith(t, client, "second")
	third := roleWith(t, client, "third")

	client.ActingAs(&user).Delete(fmt.Sprintf("/setting/roles/%d", first.ID)).AssertRedirect("/setting/roles")
	client.AssertDatabaseMissing("roles", db.Values{"id": first.ID})

	client.ActingAs(&user).
		Post("/setting/roles/bulk-delete", url.Values{"ids[]": {
			strconv.FormatInt(second.ID, 10),
			strconv.FormatInt(third.ID, 10),
		}}).
		AssertRedirect("/setting/roles")
	client.AssertDatabaseMissing("roles", db.Values{"id": second.ID})
	client.AssertDatabaseMissing("roles", db.Values{"id": third.ID})
}

func TestEachRoleRouteNeedsItsOwnPermission(t *testing.T) {
	client := tests.New(t)
	viewer := client.Create(factories.User)
	assignRole(t, client, &viewer, "viewer", "role.view")
	target := roleWith(t, client, "target")
	path := fmt.Sprintf("/setting/roles/%d", target.ID)

	client.ActingAs(&viewer).Post("/setting/roles", url.Values{"name": {"sneaky"}}).AssertForbidden()
	client.ActingAs(&viewer).Get(path + "/edit").AssertForbidden()
	client.ActingAs(&viewer).Put(path, url.Values{"name": {"renamed"}}).AssertForbidden()
	client.ActingAs(&viewer).Delete(path).AssertForbidden()
	client.ActingAs(&viewer).Post("/setting/roles/bulk-delete", url.Values{"ids[]": {strconv.FormatInt(target.ID, 10)}}).AssertForbidden()

	client.AssertDatabaseHas("roles", db.Values{"id": target.ID, "name": "target"})
	client.AssertDatabaseMissing("roles", db.Values{"name": "sneaky"})
}

func TestTheSuperAdminRoleCannotBeChangedOrDeleted(t *testing.T) {
	client := tests.New(t)
	user := roleManager(t, client)
	superAdmin := roleWith(t, client, models.SuperAdmin)
	path := fmt.Sprintf("/setting/roles/%d", superAdmin.ID)

	client.ActingAs(&user).From(path+"/edit").Put(path, url.Values{"name": {"root"}}).AssertRedirectBackWithErrors("errors")
	client.ActingAs(&user).From("/setting/roles").Delete(path).AssertRedirectBackWithErrors("errors")
	client.ActingAs(&user).From("/setting/roles").
		Post("/setting/roles/bulk-delete", url.Values{"ids[]": {strconv.FormatInt(superAdmin.ID, 10)}}).
		AssertRedirectBackWithErrors("errors")

	client.AssertDatabaseHas("roles", db.Values{"id": superAdmin.ID, "name": models.SuperAdmin})
}

func roleManager(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	user := client.Create(factories.User)
	assignRole(t, client, &user, "role-manager", "role.view", "role.create", "role.update", "role.delete")

	return user
}

func permissionNamed(t *testing.T, client *laraveltest.Client, name string) models.Permission {
	t.Helper()

	permission, err := model.Query[models.Permission]().WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return permission
}
