// Package inbox is a notification channel that stores messages in the notifications table, where the
// bell in the sidebar reads them. The framework has mail, SMS, and Slack channels but no database one.
package inbox

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/models"
)

// Notifiable receives inbox messages; its route is the ID of the user whose inbox they land in.
type Notifiable interface {
	InboxUserID() int64
}

// Message is one inbox entry. Type names the kind of notification, so pages can tell them apart; URL is a
// path in the app that opening the notification visits.
type Message struct {
	Type  string `json:"type"`
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
}

func (m Message) Validate() error {
	switch {
	case m.Title == "":
		return errors.New("an inbox message needs a title")
	case len(m.Title) > 255:
		return errors.New("an inbox message's title holds at most 255 characters")
	case m.URL != "" && (!strings.HasPrefix(m.URL, "/") || strings.HasPrefix(m.URL, "//")):
		return errors.New("an inbox message's URL must be a path in the app, such as /settings/security")
	}

	return nil
}

var Channel = notification.NewChannel("inbox", Notifiable.InboxUserID, deliver)

func deliver(ctx context.Context, userID int64, message Message) error {
	entry := models.Notification{UserID: userID, Type: message.Type, Title: message.Title}
	if message.Body != "" {
		entry.Body = &message.Body
	}
	if message.URL != "" {
		entry.URL = &message.URL
	}

	return model.Create(ctx, &entry)
}
