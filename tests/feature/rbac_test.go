package feature_test

import (
	"errors"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/modules"
	"app/repositories"
	"app/services"
	"app/tests"
)

func TestPermissionNamesCombineDirectAndRolePermissions(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	assignRole(t, client, &user, "editor", "role.view", "role.create")

	for _, name := range []string{"role.view", "user.view"} {
		permission, err := services.From(ctx).Permissions.FindOrCreate(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		if err := model.Attach(ctx, &user, "permissions", permission.ID); err != nil {
			t.Fatal(err)
		}
	}

	names, err := services.From(ctx).Users.PermissionNames(ctx, &user)
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{"role.create", "role.view", "user.view"}; !slices.Equal(names, want) {
		t.Fatalf("got %v, want %v", names, want)
	}
}

func TestAssigningARoleTwiceKeepsOneLink(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	role := assignRole(t, client, &user, "editor")
	if err := services.From(client.Context()).Users.AssignRole(client.Context(), &user, role); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("model_has_roles", 1)
	client.AssertDatabaseHas("model_has_roles", db.Values{"role_id": role.ID, "model_type": "user", "model_id": user.ID})
}

func TestUsersCannotDeleteTheirOwnAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	ctx := client.ActingAs(&user).Context()

	err := services.From(ctx).Users.Delete(ctx, user.ID)

	assertRefusal(t, err, "You cannot delete your own account.")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID})
}

func TestTheLastSuperAdminCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	operator := client.Create(factories.User)
	first := client.Create(factories.User)
	assignRole(t, client, &first, models.SuperAdmin)
	ctx := client.ActingAs(&operator).Context()
	users := services.From(ctx).Users

	refusal := "That would delete the last super-admin. Assign the role to another user first."
	assertRefusal(t, users.Delete(ctx, first.ID), refusal)
	_, err := users.DeleteMany(ctx, []int64{first.ID})
	assertRefusal(t, err, refusal)

	second := client.Create(factories.User)
	assignRole(t, client, &second, models.SuperAdmin)
	if err := users.Delete(ctx, first.ID); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("users", db.Values{"id": first.ID, "deleted_at": nil})
}

func TestTheRbacSeederGivesSuperAdminEveryPermission(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"ADMIN_EMAIL":    "root@example.com",
		"ADMIN_PASSWORD": "seeded-password",
	}))

	client.Seed("rbac").Seed("rbac")

	ctx := client.Context()
	admin, err := services.From(ctx).Users.FindByEmail(ctx, "root@example.com")
	if err != nil {
		t.Fatal(err)
	}

	names, err := services.From(ctx).Users.PermissionNames(ctx, &admin)
	if err != nil {
		t.Fatal(err)
	}

	want := modules.AllPermissions()
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Fatalf("super-admin holds %v, want %v", names, want)
	}
	if !hash.Check("seeded-password", admin.Password) {
		t.Fatal("the admin's password is not ADMIN_PASSWORD")
	}
	client.AssertDatabaseCount("model_has_roles", 1)
}

func TestPagesShareTheSignedInUsersPermissions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	assignRole(t, client, &user, "editor", "role.view")

	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertProp("auth.permissions", []string{"role.view"})
	client.Get("/").AssertOK().AssertProp("auth.permissions", []string{})
}

func TestPermissionMiddlewareChecksEachRoutesPermission(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/setting/roles").AssertRedirect("/login")
	client.ActingAs(&user).Get("/setting/roles").AssertForbidden()

	assignRole(t, client, &user, "viewer", "role.view")
	client.ActingAs(&user).Get("/setting/roles").AssertOK()
	client.ActingAs(&user).Get("/setting/roles/create").AssertForbidden()
}

func TestSuperAdminsMayDoAnythingIncludingPermissionsCreatedLater(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	assignRole(t, client, &admin, models.SuperAdmin)

	client.ActingAs(&admin).Get("/setting/users").AssertOK()

	ctx := client.Context()
	if _, err := services.From(ctx).Permissions.FindOrCreate(ctx, "campaign.create"); err != nil {
		t.Fatal(err)
	}
	access, err := services.From(ctx).Users.Access(ctx, &admin)
	if err != nil {
		t.Fatal(err)
	}
	if !access.SuperAdmin || !access.Can("campaign.create") || !slices.Contains(access.Permissions, "campaign.create") {
		t.Fatalf("super-admin access is %+v", access)
	}
}

// assignRole gives user the named role holding exactly permissions, creating both as needed.
func assignRole(t *testing.T, client *laraveltest.Client, user *models.User, roleName string, permissions ...string) models.Role {
	t.Helper()

	role := roleWith(t, client, roleName, permissions...)
	if err := services.From(client.Context()).Users.AssignRole(client.Context(), user, role); err != nil {
		t.Fatal(err)
	}

	return role
}

func roleWith(t *testing.T, client *laraveltest.Client, roleName string, permissions ...string) models.Role {
	t.Helper()
	ctx := client.Context()
	svc := services.From(ctx)

	role, err := svc.Roles.FindOrCreate(ctx, roleName)
	if err != nil {
		t.Fatal(err)
	}

	ids := make([]int64, len(permissions))
	for i, name := range permissions {
		permission, err := svc.Permissions.FindOrCreate(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = permission.ID
	}

	if err := svc.Roles.SyncPermissions(ctx, &role, ids); err != nil {
		t.Fatal(err)
	}

	return role
}

func assertRefusal(t *testing.T, err error, message string) {
	t.Helper()

	var refusal repositories.UserMessageError
	if !errors.As(err, &refusal) || refusal.Message != message {
		t.Fatalf("got %v, want the refusal %q", err, message)
	}
}

func TestTheSidebarLinksOnlyModulesTheUserMayView(t *testing.T) {
	client := tests.New(t)
	auditor := client.Create(factories.User)
	assignRole(t, client, &auditor, "auditor", "activity.view")
	admin := client.Create(factories.User)
	assignRole(t, client, &admin, models.SuperAdmin)

	client.Get("/").AssertProp("navigation", []modules.Nav{})
	client.ActingAs(&auditor).Get("/dashboard").AssertProp("navigation", []modules.Nav{modules.Activities.Nav})

	every := []modules.Nav{}
	for _, module := range modules.All {
		if module.Nav.Title != "" {
			every = append(every, module.Nav)
		}
	}
	client.ActingAs(&admin).Get("/dashboard").AssertProp("navigation", every)
}

func TestSuperAdminsListEveryModulePermissionBeforeTheSeederRuns(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	assignRole(t, client, &admin, models.SuperAdmin)

	access, err := services.From(client.Context()).Users.Access(client.Context(), &admin)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range modules.AllPermissions() {
		if !slices.Contains(access.Permissions, name) {
			t.Errorf("the super-admin's permissions %v lack %s", access.Permissions, name)
		}
	}
}
