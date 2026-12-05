// Package totp implements the time-based one-time passwords (RFC 6238) that authenticator apps generate:
// HMAC-SHA1 over 30-second steps, six digits.
package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"

	"rsc.io/qr"
)

const (
	period = 30
	digits = 6
	// window accepts the step before and after the current one, for clocks that drift...
	window = 1
)

var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret returns a random 160-bit key, base32-encoded as authenticator apps expect.
func NewSecret() (string, error) {
	key := make([]byte, 20)
	if _, err := rand.Read(key); err != nil {
		return "", err
	}

	return encoding.EncodeToString(key), nil
}

// Code returns the code for the step that holds at.
func Code(secret string, at time.Time) (string, error) {
	return codeAt(secret, stepOf(at))
}

// Verify reports whether code is valid at at, and the step it belongs to, so a caller can refuse to
// accept the same step twice.
func Verify(secret, code string, at time.Time) (step int64, ok bool, err error) {
	code = strings.ReplaceAll(code, " ", "")
	if len(code) != digits {
		return 0, false, nil
	}

	current := stepOf(at)
	for step := current - window; step <= current+window; step++ {
		expected, err := codeAt(secret, step)
		if err != nil {
			return 0, false, err
		}
		if subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			return step, true, nil
		}
	}

	return 0, false, nil
}

// URI is the otpauth:// link an authenticator app reads from the QR code.
func URI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	query := url.Values{
		"secret":    {secret},
		"issuer":    {issuer},
		"algorithm": {"SHA1"},
		"digits":    {fmt.Sprint(digits)},
		"period":    {fmt.Sprint(period)},
	}

	return "otpauth://totp/" + label + "?" + query.Encode()
}

// QRCodeSVG draws text as a QR code with a four-module quiet zone, scaled by its viewBox.
func QRCodeSVG(text string) (string, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return "", err
	}

	const quiet = 4
	size := code.Size + 2*quiet

	var path strings.Builder
	for y := range code.Size {
		for x := range code.Size {
			if code.Black(x, y) {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x+quiet, y+quiet)
			}
		}
	}

	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges"><rect width="100%%" height="100%%" fill="#fff"/><path fill="#000" d="%s"/></svg>`,
		size, size, path.String(),
	), nil
}

func stepOf(at time.Time) int64 {
	return at.Unix() / period
}

func codeAt(secret string, step int64) (string, error) {
	key, err := encoding.DecodeString(strings.ToUpper(secret))
	if err != nil {
		return "", fmt.Errorf("totp: decode secret: %w", err)
	}

	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))

	mac := hmac.New(sha1.New, key)
	mac.Write(counter[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff

	return fmt.Sprintf("%0*d", digits, value%1_000_000), nil
}
