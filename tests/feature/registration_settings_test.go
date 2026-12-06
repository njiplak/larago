package feature_test

import (
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestClosedRegistrationHidesTheSignUpForm(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"AUTH_REGISTRATION": "closed"}))

	client.Get("/register").AssertNotFound()
	client.Post("/register", signUp("Pat", "pat@example.com")).AssertNotFound()
	client.Get("/login").AssertProp("features.registration", "closed")
}

func TestAnUnknownRegistrationModeClosesSignUp(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"AUTH_REGISTRATION": "opne"}))

	client.Get("/register").AssertNotFound()
}

func TestInviteOnlyRegistrationNeedsAnInvitationForThatEmail(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"AUTH_REGISTRATION": "invite"}))
	emails := mailtest.New(client)
	manager := client.Create(factories.User)
	assignRole(t, client, &manager, "user-manager", "user.view", "user.create")

	client.Get("/register").AssertForbidden()

	client.ActingAs(&manager).Get("/setting/users/invitations/create").AssertOK().AssertInertia("setting/users/Invite")
	client.ActingAs(&manager).
		Post("/setting/users/invitations", url.Values{"email": {"Pat@Example.com"}}).
		AssertRedirect("/setting/users")
	client.AssertDatabaseHas("activity_log", db.Values{"event": "user-invited", "causer_id": manager.ID})

	sent := emails.Queued[mails.Invitation]()
	if len(sent) != 1 || !sent[0].Email.HasTo("pat@example.com") {
		t.Fatalf("queued %d invitations, want one to pat@example.com", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	invitation := link.RequestURI()

	client.Get(invitation).AssertOK().AssertProp("invitedEmail", "pat@example.com")
	client.From(invitation).Post(invitation, signUp("Sam", "sam@example.com")).AssertRedirectBackWithErrors("email")
	client.Post(invitation, signUp("Pat", "pat@example.com")).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("users", db.Values{"email": "pat@example.com"})
}

func TestInvitationsNeedInviteOnlySignUp(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.User)
	assignRole(t, client, &manager, "user-manager", "user.view", "user.create")

	client.ActingAs(&manager).Get("/setting/users/invitations/create").AssertNotFound()
}

func TestInvitationsNeedAnUnusedEmail(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"AUTH_REGISTRATION": "invite"}))
	manager := client.Create(factories.User)
	assignRole(t, client, &manager, "user-manager", "user.view", "user.create")

	client.ActingAs(&manager).From("/setting/users/invitations/create").
		Post("/setting/users/invitations", url.Values{"email": {manager.Email}}).
		AssertRedirectBackWithErrors("email")
}

func TestNewSignUpsGetTheDefaultRole(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"AUTH_DEFAULT_ROLE": "member"}))
	roleWith(t, client, "member", "role.view")

	client.Post("/register", signUp("Pat", "pat@example.com")).AssertRedirect("/dashboard")

	if roles := rolesOf(t, client, "pat@example.com"); !slices.Equal(roles, []string{"member"}) {
		t.Fatalf("the new user holds %v, want [member]", roles)
	}
}

func TestTheDefaultRoleIsNeverSuperAdmin(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"AUTH_DEFAULT_ROLE": models.SuperAdmin}))
	roleWith(t, client, models.SuperAdmin)

	client.Post("/register", signUp("Sam", "sam@example.com")).AssertRedirect("/dashboard")

	if roles := rolesOf(t, client, "sam@example.com"); len(roles) != 0 {
		t.Fatalf("the new user holds %v, want no role", roles)
	}
}

func TestVerifiedEmailCanBeRequiredForTheApp(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"AUTH_VERIFY_EMAIL": "true"}))
	unverified := client.Create(factories.User.State(factories.Unverified))
	verified := client.Create(factories.User)

	client.ActingAs(&unverified).Get("/dashboard").AssertRedirect("/email/verify")
	client.ActingAs(&unverified).Get("/settings/profile").AssertOK()
	client.ActingAs(&verified).Get("/dashboard").AssertOK()
}

func TestUnverifiedUsersReachTheAppByDefault(t *testing.T) {
	client := tests.New(t)
	unverified := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&unverified).Get("/dashboard").AssertOK()
}

func signUp(name, email string) url.Values {
	return url.Values{
		"name":                  {name},
		"email":                 {email},
		"password":              {"secret-password"},
		"password_confirmation": {"secret-password"},
	}
}

func rolesOf(t *testing.T, client *laraveltest.Client, email string) []string {
	t.Helper()

	user, err := model.Query[models.User]().WhereEq("email", email).With("roles").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	names := []string{}
	for _, role := range user.Roles {
		names = append(names, role.Name)
	}

	return names
}
