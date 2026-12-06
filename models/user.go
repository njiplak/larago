package models

import (
	"context"
	"time"

	medialibrary "github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/feature"
	"go.laravel.com/mail"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at"`

	Provider   *social.Provider `json:"provider"`
	ProviderID *string          `json:"-"`

	TwoFactorSecret        *crypt.Encrypted[string]   `json:"-"`
	TwoFactorRecoveryCodes *crypt.Encrypted[[]string] `json:"-"`
	TwoFactorConfirmedAt   *time.Time                 `json:"two_factor_confirmed_at"`

	Roles       []Role               `json:"roles,omitzero" model:"morph_to_many,name=model,table=model_has_roles"`
	Permissions []Permission         `json:"permissions,omitzero" model:"morph_to_many,name=model,table=model_has_permissions"`
	Media       []medialibrary.Media `json:"media,omitzero" model:"morph_many,name=owner"`
}

const AvatarCollection = "avatar"

var UserMedia = medialibrary.StaticProfile{
	MediaCollections: []medialibrary.Collection{{
		Name:             AvatarCollection,
		OnlyKeepLatest:   1,
		AcceptsMIMETypes: []string{"image/jpeg", "image/png", "image/webp"},
	}},
	MediaConversions: []medialibrary.Conversion{
		{Name: "thumb", Width: 96, Height: 96, Fit: "crop"},
	},
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) InboxUserID() int64 {
	return u.ID
}

// FeatureScope is the key the user's feature flag values are stored under.
func (u *User) FeatureScope() string {
	return feature.KeyOf("User", u.ID)
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
