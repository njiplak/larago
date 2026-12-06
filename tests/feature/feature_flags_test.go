package feature_test

import (
	"testing"

	"app/database/factories"
	"app/features"
	"app/tests"
)

func TestPagesReceiveEveryFeatureFlag(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	flags := client.ActingAs(&user).Get("/dashboard").Prop[map[string]any]("flags")

	if len(flags) != len(features.All) {
		t.Fatalf("the page got flags %v, want one for each of the %d in features.All", flags, len(features.All))
	}
}
