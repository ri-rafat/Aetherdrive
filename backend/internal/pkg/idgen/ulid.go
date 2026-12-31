// Package idgen generates lexicographically sortable ULIDs (Crockford
// base32, 26 chars: 48-bit ms timestamp + 80-bit crypto-random) for user
// and entity IDs. Zero dependencies.
package idgen

import (
	crand "crypto/rand"
	"encoding/base64"
	"errors"
	"time"
)

// base64URLRaw is unpadded base64url (session tokens are URL/cookie safe).
var base64URLRaw = base64.RawURLEncoding

// Crockford base32 alphabet (no I, L, O, U).
const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// NewULID returns a new time-ordered 26-character ULID string.
func NewULID() (string, error) {
	var entropy [10]byte
	if _, err := crand.Read(entropy[:]); err != nil {
		return "", errors.New("idgen: crypto/rand failure: " + err.Error())
	}

	var out [26]byte
	// First 10 chars: 48-bit millisecond timestamp, most significant first.
	ts := uint64(time.Now().UnixMilli()) & 0x0000_FFFF_FFFF_FFFF
	var tchars [10]byte
	for i := 9; i >= 0; i-- {
		tchars[i] = alphabet[ts&0x1F]
		ts >>= 5
	}
	copy(out[:10], tchars[:])

	// Last 16 chars: 80 entropy bits, exactly 16 five-bit groups.
	var rchars [16]byte
	idx, val, bit := 0, 0, 0
	for _, b := range entropy {
		for i := 7; i >= 0; i-- {
			val = val<<1 | int((b>>uint(i))&1)
			bit++
			if bit == 5 {
				rchars[idx] = alphabet[val]
				idx, val, bit = idx+1, 0, 0
			}
		}
	}
	copy(out[10:], rchars[:])

	return string(out[:]), nil
}

// NewHexToken returns n random bytes encoded as lower-case hex (2n chars).
// Used for opaque session IDs.
func NewHexToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := crand.Read(b); err != nil {
		return "", errors.New("idgen: crypto/rand failure: " + err.Error())
	}
	const hexDigits = "0123456789abcdef"
	out := make([]byte, n*2)
	for i, v := range b {
		out[i*2] = hexDigits[v>>4]
		out[i*2+1] = hexDigits[v&0x0F]
	}
	return string(out), nil
}

// NewBase64URLToken returns n random bytes encoded as unpadded base64url.
// Used for opaque session bearer tokens (43 chars for n=32).
func NewBase64URLToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := crand.Read(b); err != nil {
		return "", errors.New("idgen: crypto/rand failure: " + err.Error())
	}
	return base64URLRaw.EncodeToString(b), nil
}
