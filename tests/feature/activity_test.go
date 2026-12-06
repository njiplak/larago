package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestRoleChangesAreLoggedWithOldAndNewValues(t *testing.T) {
	client := tests.New(t)
	user := roleManager(t, client)
	ctx := client.ActingAs(&user).Context()
	roles := services.From(ctx).Roles
	view := permissionNamed(t, client, "role.view")

	writer := models.Role{Name: "writer"}
	if err := roles.CreateWithPermissions(ctx, &writer, []int64{view.ID}); err != nil {
		t.Fatal(err)
	}
	if err := roles.UpdateWithPermissions(ctx, &writer, db.Values{"name": "author"}, nil); err != nil {
		t.Fatal(err)
	}

	logged, err := model.Query[models.Activity]().WhereEq("event", "updated").WhereEq("subject_id", subjectKey(writer.ID)).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	properties := logged.Properties.V
	old, _ := properties["old"].(map[string]any)
	changed, _ := properties["attributes"].(map[string]any)
	if old["name"] != "writer" || changed["name"] != "author" {
		t.Fatalf("logged %v, want name writer -> author", properties)
	}
	if permissions, _ := old["permissions"].([]any); len(permissions) != 1 || permissions[0] != "role.view" {
		t.Fatalf("old permissions are %v, want [role.view]", old["permissions"])
	}
	if permissions, _ := changed["permissions"].([]any); len(permissions) != 0 {
		t.Fatalf("new permissions are %v, want none", changed["permissions"])
	}
	if logged.CauserID == nil || *logged.CauserID != user.ID {
		t.Fatalf("causer is %v, want user %d", logged.CauserID, user.ID)
	}
}

func TestTheActivityLogNeverHoldsPasswords(t *testing.T) {
	client := tests.New(t)
	manager := userManager(t, client)

	client.ActingAs(&manager).
		Post("/setting/users", url.Values{"name": {"Pat"}, "email": {"pat@example.com"}, "password": {"secret-password"}}).
		AssertRedirect("/setting/users")

	logged, err := model.Query[models.Activity]().WhereEq("event", "created").WhereEq("subject_type", "user").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	attributes, _ := logged.Properties.V["attributes"].(map[string]any)
	if _, ok := attributes["password"]; ok || attributes["email"] != "pat@example.com" {
		t.Fatalf("logged attributes %v", attributes)
	}
}

func TestTheActivityPageListsNewestFirstForViewersOnly(t *testing.T) {
	client := tests.New(t)
	viewer := client.Create(factories.User)
	assignRole(t, client, &viewer, "auditor", "activity.view")
	stranger := client.Create(factories.User)
	created := createRoles(t, client, "first", "second")

	client.ActingAs(&viewer).Get("/setting/activities").
		AssertOK().
		AssertInertia("setting/activities/Index").
		AssertProp("activities.items.0.subject_id", subjectKey(created[1].ID)).
		AssertProp("activities.items.1.subject_id", subjectKey(created[0].ID))

	client.ActingAs(&viewer).Get("/setting/activities?filter[event]=deleted").AssertOK().AssertPropMissing("activities.items.0")
	client.ActingAs(&stranger).Get("/setting/activities").AssertForbidden()
}

// subjectKey is how the activity log stores a subject's ID: as text, so UUID and ULID keys fit too.
func subjectKey(id int64) string {
	return strconv.FormatInt(id, 10)
}
