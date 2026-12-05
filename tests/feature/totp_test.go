package feature_test

import (
	"strings"
	"testing"
	"time"

	"app/support/totp"
)

// rfcSecret is RFC 6238's SHA-1 test key, "12345678901234567890", in base32.
const rfcSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func TestCodesMatchTheRFC6238TestVectors(t *testing.T) {
	for unix, want := range map[int64]string{
		59:         "287082",
		1111111109: "081804",
		1111111111: "050471",
		1234567890: "005924",
		2000000000: "279037",
	} {
		got, err := totp.Code(rfcSecret, time.Unix(unix, 0))
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("Code at %d = %s, want %s", unix, got, want)
		}
	}
}

func TestVerifyAcceptsOneStepOfClockDriftAndNoMore(t *testing.T) {
	now := time.Unix(1234567890, 0)
	code, err := totp.Code(rfcSecret, now)
	if err != nil {
		t.Fatal(err)
	}

	for _, drift := range []time.Duration{-30 * time.Second, 0, 30 * time.Second} {
		if _, ok, err := totp.Verify(rfcSecret, code, now.Add(drift)); err != nil || !ok {
			t.Errorf("Verify with %v drift = %v, %v; want accepted", drift, ok, err)
		}
	}
	for _, drift := range []time.Duration{-90 * time.Second, 90 * time.Second} {
		if _, ok, _ := totp.Verify(rfcSecret, code, now.Add(drift)); ok {
			t.Errorf("Verify with %v drift accepted the code", drift)
		}
	}
	if _, ok, _ := totp.Verify(rfcSecret, "12345", now); ok {
		t.Error("Verify accepted a five-digit code")
	}
}

func TestNewSecretsAreDistinctAndUsable(t *testing.T) {
	first, err := totp.NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	second, err := totp.NewSecret()
	if err != nil {
		t.Fatal(err)
	}

	if first == second || len(first) != 32 {
		t.Fatalf("secrets %q and %q, want two distinct 32-character keys", first, second)
	}
	if _, err := totp.Code(first, time.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestTheURIAndQRCodeCarryTheSecret(t *testing.T) {
	uri := totp.URI("Larago", "taylor@example.com", rfcSecret)
	if !strings.HasPrefix(uri, "otpauth://totp/Larago:taylor@example.com?") || !strings.Contains(uri, "secret="+rfcSecret) {
		t.Fatalf("uri is %s", uri)
	}

	svg, err := totp.QRCodeSVG(uri)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, `d="M`) {
		t.Fatalf("svg is %.80s…", svg)
	}
}
