package totp

import (
	"testing"
	"time"
)

// RFC 6238 SHA1 reference secret "12345678901234567890" (Base32).
const rfcSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

// TestRFC6238Vectors checks the published TEST vectors (truncated to the
// 6-digit authenticator-app form used by this package).
func TestRFC6238Vectors(t *testing.T) {
	vectors := []struct {
		unix int64
		code string
	}{
		{59, "287082"},
		{1111111109, "081804"},
		{1111111111, "050471"},
		{1234567890, "005924"},
		{2000000000, "279037"},
		{20000000000, "353130"},
	}
	for _, v := range vectors {
		got, err := Code(rfcSecret, time.Unix(v.unix, 0).UTC())
		if err != nil {
			t.Fatalf("Code(%d): %v", v.unix, err)
		}
		if got != v.code {
			t.Errorf("Code(%d) = %s, want %s", v.unix, got, v.code)
		}
		if !Verify(rfcSecret, v.code, time.Unix(v.unix, 0).UTC()) {
			t.Errorf("Verify(%d, %s) = false, want true", v.unix, v.code)
		}
	}
}

func TestClockSkewTolerance(t *testing.T) {
	now := time.Unix(1234567890, 0).UTC()
	code, err := Code(rfcSecret, now)
	if err != nil {
		t.Fatalf("Code: %v", err)
	}
	if !Verify(rfcSecret, code, now.Add(-29*time.Second)) {
		t.Error("previous step must be accepted (±1 step)")
	}
	if !Verify(rfcSecret, code, now.Add(29*time.Second)) {
		t.Error("next step must be accepted (±1 step)")
	}
	if Verify(rfcSecret, code, now.Add(91*time.Second)) {
		t.Error("code two steps away must be rejected")
	}
}

func TestWrongCodeRejected(t *testing.T) {
	now := time.Unix(1234567890, 0).UTC()
	if Verify(rfcSecret, "000000", now) {
		t.Error("wrong code accepted")
	}
	if Verify(rfcSecret, "12345", now) {
		t.Error("short code accepted")
	}
	if Verify("not-base32!!", "123456", now) {
		t.Error("invalid secret accepted")
	}
}

func TestGenerateSecretRoundTrip(t *testing.T) {
	a, err := GenerateSecret()
	if err != nil {
		t.Fatalf("GenerateSecret: %v", err)
	}
	b, _ := GenerateSecret()
	if a == b || len(a) != 32 {
		t.Fatalf("unexpected secret %q len=%d", a, len(a))
	}
	now := time.Now()
	code, err := Code(a, now)
	if err != nil || !Verify(a, code, now) {
		t.Fatalf("generated secret failed round-trip: %v", err)
	}
}

func TestURIBuilder(t *testing.T) {
	uri := URI("AetherDrive", "user@example.com", rfcSecret)
	want := "otpauth://totp/AetherDrive:user@example.com?secret=" + rfcSecret +
		"&issuer=AetherDrive&algorithm=SHA1&digits=6&period=30"
	if uri != want {
		t.Errorf("URI = %s, want %s", uri, want)
	}
}
