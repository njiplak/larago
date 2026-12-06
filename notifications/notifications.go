// Package notifications holds the app's notifications, each sent with notification.Queue to the users it
// concerns, on the inbox channel and, where it matters outside the app, by email.
package notifications

import (
	"fmt"

	"go.laravel.com/notification"

	"app/mails"
	"app/models"
	"app/support/inbox"
)

// UserRegistered tells administrators that someone signed up.
type UserRegistered struct {
	User models.User
}

func (n UserRegistered) Messages(*models.User) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{inbox.Message{
			Type:  "user-registered",
			Title: "New sign-up: " + n.User.Name,
			Body:  n.User.Email,
			URL:   fmt.Sprintf("/setting/users/%d/edit", n.User.ID),
		}},
	}, nil
}

// PasswordChanged warns a user that their password changed, by email too, since whoever changed it may
// be the only one who can still sign in.
type PasswordChanged struct{}

func (PasswordChanged) Messages(user *models.User) (notification.Messages, error) {
	return notification.Messages{
		Mail: mails.PasswordChanged{Name: user.Name},
		Channels: []any{inbox.Message{
			Type:  "password-changed",
			Title: "Your password was changed",
			Body:  "If this wasn't you, reset your password and log out your other devices.",
			URL:   "/settings/security",
		}},
	}, nil
}
