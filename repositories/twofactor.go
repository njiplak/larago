package repositories

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/totp"
)

// TwoFactorRepository enrolls users in authenticator-app codes and checks their second factor at login.
// When the feature is off, Enabled is false for everyone, so enrolled users sign in with their password
// alone and are challenged again if it is switched back on.
type TwoFactorRepository interface {
	Available() bool
	Enabled(user *models.User) bool
	Pending(user *models.User) bool
	Enable(ctx context.Context, user *models.User) error
	Confirm(ctx context.Context, user *models.User, code string) (bool, error)
	Disable(ctx context.Context, user *models.User) error
	Reset(ctx context.Context, user *models.User) error
	SecretKey(user *models.User) string
	QRCodeSVG(ctx context.Context, user *models.User) (string, error)
	RecoveryCodes(user *models.User) []string
	RegenerateRecoveryCodes(ctx context.Context, user *models.User) error
	VerifyCode(ctx context.Context, user *models.User, code string) (bool, error)
	ConsumeRecoveryCode(ctx context.Context, user *models.User, code string) (bool, error)
}

const recoveryCodeCount = 8

type twoFactor struct {
	available bool
}

func NewTwoFactor(available bool) TwoFactorRepository {
	return twoFactor{available: available}
}

func (t twoFactor) Available() bool {
	return t.available
}

func (t twoFactor) Enabled(user *models.User) bool {
	return t.available && user.TwoFactorSecret != nil && user.TwoFactorConfirmedAt != nil
}

func (t twoFactor) Pending(user *models.User) bool {
	return user.TwoFactorSecret != nil && user.TwoFactorConfirmedAt == nil
}

func (t twoFactor) Enable(ctx context.Context, user *models.User) error {
	secret, err := totp.NewSecret()
	if err != nil {
		return err
	}

	return model.Update(ctx, user, db.Values{
		"two_factor_secret":         secret,
		"two_factor_recovery_codes": newRecoveryCodes(),
		"two_factor_confirmed_at":   nil,
	})
}

func (t twoFactor) Confirm(ctx context.Context, user *models.User, code string) (bool, error) {
	passed, err := t.VerifyCode(ctx, user, code)
	if err != nil || !passed {
		return false, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"two_factor_confirmed_at": date.Now(ctx)}); err != nil {
			return err
		}

		return record(ctx, "two-factor-enabled", user, map[string]any{})
	})

	return err == nil, err
}

func (t twoFactor) Disable(ctx context.Context, user *models.User) error {
	return t.clear(ctx, user, "two-factor-disabled", map[string]any{})
}

// Reset is the support path for a user who lost both their device and their recovery codes: the secret
// is destroyed, not suspended, so the only way back is a fresh enrollment.
func (t twoFactor) Reset(ctx context.Context, user *models.User) error {
	return t.clear(ctx, user, "two-factor-reset", map[string]any{"was_enrolled": user.TwoFactorConfirmedAt != nil})
}

func (t twoFactor) SecretKey(user *models.User) string {
	if user.TwoFactorSecret == nil {
		return ""
	}

	return user.TwoFactorSecret.Value
}

func (t twoFactor) QRCodeSVG(ctx context.Context, user *models.User) (string, error) {
	return totp.QRCodeSVG(totp.URI(config.From(ctx).App.Name, user.Email, t.SecretKey(user)))
}

func (t twoFactor) RecoveryCodes(user *models.User) []string {
	if user.TwoFactorRecoveryCodes == nil {
		return []string{}
	}

	return user.TwoFactorRecoveryCodes.Value
}

func (t twoFactor) RegenerateRecoveryCodes(ctx context.Context, user *models.User) error {
	return model.Update(ctx, user, db.Values{"two_factor_recovery_codes": newRecoveryCodes()})
}

// VerifyCode accepts each code once. A code someone watched the user type, or phished, is spent the
// moment the user signs in with it...
func (t twoFactor) VerifyCode(ctx context.Context, user *models.User, code string) (bool, error) {
	if user.TwoFactorSecret == nil {
		return false, nil
	}

	step, ok, err := totp.Verify(user.TwoFactorSecret.Value, code, date.Now(ctx))
	if err != nil || !ok {
		return false, err
	}

	return cache.Add(ctx, fmt.Sprintf("two-factor:%d:%d", user.ID, step), true, 2*time.Minute)
}

// ConsumeRecoveryCode locks the user's row, so two requests can't both spend the same code.
func (t twoFactor) ConsumeRecoveryCode(ctx context.Context, user *models.User, code string) (bool, error) {
	consumed := false

	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.User]().LockForUpdate().Find(ctx, user.ID)
		if err != nil {
			return err
		}

		codes := t.RecoveryCodes(&locked)
		index := slices.IndexFunc(codes, func(stored string) bool {
			return subtle.ConstantTimeCompare([]byte(stored), []byte(code)) == 1
		})
		if index < 0 {
			return nil
		}

		consumed = true

		return model.Update(ctx, user, db.Values{"two_factor_recovery_codes": slices.Delete(slices.Clone(codes), index, index+1)})
	})

	return consumed, err
}

func (t twoFactor) clear(ctx context.Context, user *models.User, event string, properties map[string]any) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		err := model.Update(ctx, user, db.Values{
			"two_factor_secret":         nil,
			"two_factor_recovery_codes": nil,
			"two_factor_confirmed_at":   nil,
		})
		if err != nil {
			return err
		}

		return record(ctx, event, user, properties)
	})
}

func newRecoveryCodes() []string {
	codes := make([]string, recoveryCodeCount)
	for i := range codes {
		codes[i] = rand.Text()[:10] + "-" + rand.Text()[:10]
	}

	return codes
}
