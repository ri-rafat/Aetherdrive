// Package totp implements RFC 6238 time-based one-time passwords with zero
// external dependencies: HMAC-SHA1, 6 digits, 30-second period, ±1 step
// clock-skew tolerance, Base32 secrets and otpauth:// URI builder.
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
)

const (
	// Period is the TOTP time step in seconds (RFC 6238 default).
	Period = 30
	// Digits is the code length (authenticator-app standard).
	Digits = 6
	// Skew is the ± clock-skew tolerance in time steps.
	Skew = 1
	// secretBytes is the decoded entropy of a generated secret.
	secretBytes = 20
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateSecret returns a fresh 20-byte Base32 secret (no padding).
func GenerateSecret() (string, error) {
	raw := make([]byte, secretBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("totp: secret: %w", err)
	}
	return b32.EncodeToString(raw), nil
}

func stepOf(t time.Time) int64 { return t.Unix() / Period }

func codeAt(secret string, step int64) (string, error) {
	key, err := b32.DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil || len(key) == 0 {
		return "", fmt.Errorf("totp: invalid secret")
	}
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))
	mac := hmac.New(sha1.New, key)
	mac.Write(counter[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := (uint32(sum[offset]&0x7f) << 24) |
		(uint32(sum[offset+1]) << 16) |
		(uint32(sum[offset+2]) << 8) |
		uint32(sum[offset+3])
	mod := uint32(1)
	for i := 0; i < Digits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", Digits, value%mod), nil
}

// Code computes the 6-digit TOTP code for secret at time t.
func Code(secret string, t time.Time) (string, error) {
	return codeAt(secret, stepOf(t))
}

// Verify reports whether code is valid for secret at now (±Skew steps).
func Verify(secret, code string, now time.Time) bool {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != Digits {
		return false
	}
	cur := stepOf(now)
	for delta := -Skew; delta <= Skew; delta++ {
		want, err := codeAt(secret, cur+int64(delta))
		if err != nil {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return true
		}
	}
	return false
}

// URI builds the otpauth:// provisioning URI for authenticator apps.
func URI(issuer, account, secret string) string {
	return fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&algorithm=SHA1&digits=%d&period=%d",
		url.PathEscape(issuer), url.PathEscape(account), secret,
		url.QueryEscape(issuer), Digits, Period)
}
