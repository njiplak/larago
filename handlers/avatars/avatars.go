package avatars

import (
	"errors"

	medialibrary "github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type UpdateAvatar struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *UpdateAvatar) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Avatar, rule.Required, rule.Image, rule.Max(2048)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateAvatar]()
	if err != nil {
		return web.Fail(err)
	}

	owner, err := medialibrary.OwnerOf(models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	_, err = services.From(r).Media.Attach(r, owner, form.Avatar, models.AvatarCollection)
	if errors.Is(err, medialibrary.ErrRejected) {
		return web.Invalid("avatar", "Upload a JPEG, PNG, or WebP image.")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Avatar updated.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	owner, err := medialibrary.OwnerOf(models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := services.From(r).Media.Clear(r, owner, models.AvatarCollection); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Avatar removed.")

	return web.Back()
}
