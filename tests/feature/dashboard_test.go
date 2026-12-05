package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheDashboardIsForSignedInUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/dashboard").AssertRedirect("/login")
	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}
