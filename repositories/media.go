package repositories

import (
	"context"
	"errors"
	"io/fs"

	medialibrary "github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/web"
)

// MediaRepository adapts spatie/laravel-medialibrary-go to the app's uploads; the package owns the media table.
type MediaRepository interface {
	Attach(ctx context.Context, owner medialibrary.Owner, upload *web.Upload, collection string) (medialibrary.Media, error)
	First(ctx context.Context, owner medialibrary.Owner, collection string) (medialibrary.Media, error)
	FirstURL(ctx context.Context, owner medialibrary.Owner, collection, conversion string) (string, error)
	Clear(ctx context.Context, owner medialibrary.Owner, collection string) error
}

type media struct{}

func NewMedia() MediaRepository {
	return media{}
}

func (media) Attach(ctx context.Context, owner medialibrary.Owner, upload *web.Upload, collection string) (medialibrary.Media, error) {
	file, err := upload.Open()
	if err != nil {
		return medialibrary.Media{}, err
	}
	defer file.Close()

	return medialibrary.From(ctx).AddMediaFromStream(owner, upload.Name, file).ToMediaCollection(ctx, collection)
}

func (media) First(ctx context.Context, owner medialibrary.Owner, collection string) (medialibrary.Media, error) {
	return medialibrary.From(ctx).First(ctx, owner, collection)
}

// FirstURL is "" for an empty collection, and the original's URL while a queued conversion is still pending.
func (media) FirstURL(ctx context.Context, owner medialibrary.Owner, collection, conversion string) (string, error) {
	library := medialibrary.From(ctx)

	first, err := library.First(ctx, owner, collection)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	url, err := library.URL(ctx, first, conversion)
	if errors.Is(err, medialibrary.ErrConversion) {
		return library.URL(ctx, first, "")
	}

	return url, err
}

func (media) Clear(ctx context.Context, owner medialibrary.Owner, collection string) error {
	return medialibrary.From(ctx).ClearMediaCollection(ctx, owner, collection)
}
