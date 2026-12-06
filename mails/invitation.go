package mails

import (
	"go.laravel.com/mail"
)

// Invitation carries a signed sign-up link while registration is invite-only.
type Invitation struct {
	AppName   string
	InvitedBy string
	URL       string
}

func (m Invitation) Build() mail.Message {
	return mail.Message{
		Subject: "You're invited to " + m.AppName,
		View:    "mails.invitation",
		Data:    m,
	}
}
