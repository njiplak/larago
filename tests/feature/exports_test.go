package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestExportingUsersFollowsTheListsFiltersAndSort(t *testing.T) {
	client := tests.New(t)
	viewer := client.Create(factories.User)
	assignRole(t, client, &viewer, "auditor", "user.view")
	client.Create(factories.User, func(u *models.User) { u.Name = "Ada Lovelace"; u.Email = "ada@example.com" })
	client.Create(factories.User, func(u *models.User) { u.Name = "Ada Byron"; u.Email = "byron@example.com" })
	client.Create(factories.User, func(u *models.User) { u.Name = "Bob"; u.Email = "bob@example.com" })

	client.ActingAs(&viewer).Get("/setting/users/export?filter[search]=ada&sort=-email").
		AssertOK().
		AssertHeaderContains("Content-Disposition", "users.csv").
		AssertSeeInOrder("ID,Name,Email,Roles", "byron@example.com", "ada@example.com").
		AssertDontSee("bob@example.com")
}

func TestExportsNeedTheListsViewPermissionAndAValidQuery(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	viewer := client.Create(factories.User)
	assignRole(t, client, &viewer, "auditor", "activity.view")

	client.Get("/setting/activities/export").AssertRedirect("/login")
	client.ActingAs(&user).Get("/setting/activities/export").AssertForbidden()
	client.ActingAs(&viewer).Get("/setting/activities/export?filter[password]=x").AssertBadRequest()
	client.ActingAs(&viewer).Get("/setting/activities/export").AssertOK().AssertSee("ID,When,Event,Subject type")
}

func TestExportedCellsCannotRunAsSpreadsheetFormulas(t *testing.T) {
	client := tests.New(t)
	viewer := client.Create(factories.User)
	assignRole(t, client, &viewer, "settings-viewer", "setting.view")
	ctx := client.Context()
	for key, value := range map[string]string{"payload": `=HYPERLINK("http://evil.example")`, "balance": "-42"} {
		if err := services.From(ctx).Settings.Create(ctx, &models.Setting{Key: key, Value: &value}); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&viewer).Get("/setting/settings/export").
		AssertOK().
		AssertSee(`'=HYPERLINK`).
		AssertSee(",-42,").
		AssertDontSee(",'-42,")
}
