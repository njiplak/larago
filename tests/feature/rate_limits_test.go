package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestPasswordFormsAllowSixTriesAMinute(t *testing.T) {
	for _, path := range []string{"/register", "/reset-password", "/confirm-password"} {
		t.Run(path, func(t *testing.T) {
			client := tests.New(t)
			sender := client
			if path == "/confirm-password" {
				user := client.Create(factories.User)
				sender = client.ActingAs(&user)
			}

			for range 6 {
				sender.From(path).Post(path, url.Values{}).AssertRedirectBack()
			}

			sender.From(path).Post(path, url.Values{}).AssertTooManyRequests()
		})
	}
}
