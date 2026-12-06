package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/support/totp"
	"app/tests"
)

func TestTwoFactorIsOffByDefault(t *testing.T) {
	client := tests.New(t)
	user := enrolledUser(t, client)

	client.Get("/two-factor-challenge").AssertNotFound()
	client.Get("/").AssertProp("features.twoFactor", false)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.ActingAs(&user).Get("/settings/two-factor").AssertNotFound()
}

func TestEnrolledUsersPassTheChallengeBeforeTheirSessionStarts(t *testing.T) {
	client := twoFactorClient(t)
	user := enrolledUser(t, client)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge").
		AssertGuest()
	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/two-factor-challenge").AssertOK().AssertInertia("auth/TwoFactorChallenge")

	code := currentCode(t, client, &user)
	client.From("/two-factor-challenge").
		Post("/two-factor-challenge", url.Values{"code": {wrongCode(code)}}).
		AssertRedirectBackWithErrors("code").
		AssertGuest()

	client.Post("/two-factor-challenge", url.Values{"code": {code}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.AssertDatabaseHas("activity_log", db.Values{"event": "two-factor-failed", "subject_id": subjectKey(user.ID)})
	client.AssertDatabaseHas("activity_log", db.Values{"event": "login", "subject_id": subjectKey(user.ID), "causer_id": user.ID})
}

func TestAnAuthenticationCodeWorksOnlyOnce(t *testing.T) {
	client := twoFactorClient(t)
	user := enrolledUser(t, client)
	code := currentCode(t, client, &user)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})
	client.Post("/two-factor-challenge", url.Values{"code": {code}}).AssertAuthenticatedAs(&user)
	client.Post("/logout", nil).AssertGuest()

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})
	client.From("/two-factor-challenge").
		Post("/two-factor-challenge", url.Values{"code": {code}}).
		AssertRedirectBackWithErrors("code").
		AssertGuest()
}

func TestRecoveryCodesWorkOnceEach(t *testing.T) {
	client := twoFactorClient(t)
	user := enrolledUser(t, client)
	recovery := user.TwoFactorRecoveryCodes.Value[0]

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})
	client.Post("/two-factor-challenge", url.Values{"recovery_code": {recovery}}).AssertAuthenticatedAs(&user)

	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if codes := stored.TwoFactorRecoveryCodes.Value; len(codes) != 7 || codes[0] == recovery {
		t.Fatalf("recovery codes left: %v", codes)
	}

	client.Post("/logout", nil)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})
	client.From("/two-factor-challenge").
		Post("/two-factor-challenge", url.Values{"recovery_code": {recovery}}).
		AssertRedirectBackWithErrors("recovery_code").
		AssertGuest()
}

func TestAPendingSignInExpiresAfterFiveMinutes(t *testing.T) {
	client := twoFactorClient(t)
	user := enrolledUser(t, client)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/two-factor-challenge")
	client.Travel(6 * time.Minute)

	client.Post("/two-factor-challenge", url.Values{"code": {currentCode(t, client, &user)}}).
		AssertRedirect("/login").
		AssertGuest()
}

func TestEnrollingAsksForThePasswordThenAWorkingCode(t *testing.T) {
	client := twoFactorClient(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/two-factor").AssertRedirect("/confirm-password")
	client.ActingAs(&user).Post("/confirm-password", url.Values{"password": {"password"}}).AssertRedirect("/settings/two-factor")

	client.ActingAs(&user).Get("/settings/two-factor").
		AssertOK().
		AssertInertia("settings/TwoFactor").
		AssertProp("enabled", false).
		AssertProp("pending", false)

	client.ActingAs(&user).Post("/settings/two-factor", nil).AssertRedirect("/settings/two-factor")

	// ActingAs keeps the user as it was passed, so reload them after each change...
	pending := reloaded(t, client, &user)
	page := client.ActingAs(&pending).Get("/settings/two-factor").AssertOK().AssertProp("pending", true)
	if svg := page.Prop[string]("qrCode"); !strings.HasPrefix(svg, "<svg") {
		t.Fatalf("qrCode prop is %.40q", svg)
	}
	if secret := page.Prop[string]("secretKey"); secret != pending.TwoFactorSecret.Value {
		t.Fatal("the page shows a different secret than the one stored")
	}

	code := currentCode(t, client, &pending)
	client.ActingAs(&pending).From("/settings/two-factor").
		Post("/settings/two-factor/confirmation", url.Values{"code": {wrongCode(code)}}).
		AssertRedirectBackWithErrors("code")
	client.ActingAs(&pending).Post("/settings/two-factor/confirmation", url.Values{"code": {code}}).
		AssertRedirect("/settings/two-factor")

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "two_factor_confirmed_at": nil})
	client.AssertDatabaseHas("activity_log", db.Values{"event": "two-factor-enabled", "subject_id": subjectKey(user.ID), "causer_id": user.ID})
	enabled := reloaded(t, client, &user)
	client.ActingAs(&enabled).Get("/settings/two-factor").
		AssertProp("enabled", true).
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("recoveryCodes", 8) })
}

func TestTurningTwoFactorOffAndRegeneratingCodes(t *testing.T) {
	client := twoFactorClient(t)
	user := enrolledUser(t, client)
	client.ActingAs(&user).Post("/confirm-password", url.Values{"password": {"password"}})

	client.ActingAs(&user).Post("/settings/two-factor/recovery-codes", nil).AssertRedirect("/settings/two-factor")
	regenerated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if regenerated.TwoFactorRecoveryCodes.Value[0] == user.TwoFactorRecoveryCodes.Value[0] {
		t.Fatal("the recovery codes were not replaced")
	}

	client.ActingAs(&user).Delete("/settings/two-factor").AssertRedirect("/settings/two-factor")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "two_factor_secret": nil, "two_factor_confirmed_at": nil})
	client.AssertDatabaseHas("activity_log", db.Values{"event": "two-factor-disabled", "subject_id": subjectKey(user.ID)})
}

func TestTheSecretIsEncryptedAtRest(t *testing.T) {
	client := twoFactorClient(t)
	user := enrolledUser(t, client)

	stored, err := db.Table("users").WhereEq("id", user.ID).Value[string](client.Context(), "two_factor_secret")
	if err != nil {
		t.Fatal(err)
	}
	if stored == "" || strings.Contains(stored, user.TwoFactorSecret.Value) {
		t.Fatalf("the secret column holds %q", stored)
	}
}

func TestAdminsWithUserUpdateCanResetTwoFactor(t *testing.T) {
	client := twoFactorClient(t)
	manager := userManager(t, client)
	viewer := client.Create(factories.User)
	assignRole(t, client, &viewer, "viewer", "user.view")
	target := enrolledUser(t, client)
	path := fmt.Sprintf("/setting/users/%d/two-factor-reset", target.ID)

	client.ActingAs(&viewer).Post(path, nil).AssertForbidden()
	client.ActingAs(&manager).Post(path, nil).AssertRedirect("/setting/users")

	client.AssertDatabaseHas("users", db.Values{"id": target.ID, "two_factor_secret": nil, "two_factor_confirmed_at": nil})
	client.AssertDatabaseHas("activity_log", db.Values{"event": "two-factor-reset", "subject_id": subjectKey(target.ID), "causer_id": manager.ID})
}

func twoFactorClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{"AUTH_TWO_FACTOR": "true"}))
}

// enrolledUser has a confirmed authenticator secret and eight recovery codes, as if they had enrolled.
func enrolledUser(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	secret, err := totp.NewSecret()
	if err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User)
	err = model.Update(client.Context(), &user, db.Values{
		"two_factor_secret":         secret,
		"two_factor_recovery_codes": []string{"AAAAAAAAAA-0000000000", "BBBBBBBBBB-1111111111", "CCCCCCCCCC-2222222222", "DDDDDDDDDD-3333333333", "EEEEEEEEEE-4444444444", "FFFFFFFFFF-5555555555", "GGGGGGGGGG-6666666666", "HHHHHHHHHH-7777777777"},
		"two_factor_confirmed_at":   date.Now(client.Context()),
	})
	if err != nil {
		t.Fatal(err)
	}

	return user
}

func reloaded(t *testing.T, client *laraveltest.Client, user *models.User) models.User {
	t.Helper()

	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}

	return fresh
}

func currentCode(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()

	code, err := totp.Code(user.TwoFactorSecret.Value, date.Now(client.Context()))
	if err != nil {
		t.Fatal(err)
	}

	return code
}

// wrongCode changes the last digit, so it can't collide with a valid code by chance.
func wrongCode(code string) string {
	last := (code[len(code)-1]-'0'+5)%10 + '0'

	return code[:len(code)-1] + string(last)
}
