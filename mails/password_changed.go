package mails

import "go.laravel.com/mail"

// PasswordChanged warns a user that their account's password changed.
type PasswordChanged struct {
	Name string
}

func (m PasswordChanged) Build() mail.Message {
	return mail.Message{
		Subject: "Your password was changed",
		View:    "mails.password-changed",
		Data:    m,
	}
}
