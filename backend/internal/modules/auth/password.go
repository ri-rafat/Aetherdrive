// Argon2id password hashing tuned for a dual-core server:
// time=1, memory=32 MiB, threads=1, keyLen=32. A counting semaphore caps
// concurrent hashes at 2 so a login burst can never saturate both cores
// (00_AI_RULES.md §3–4). Encoded as a PHC string:
//
//	$argon2id$v=19$m=32768,t=1,p=1$<salt-b64>$<hash-b64>
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argon2Time    = 1
	argon2Memory  = 32 * 1024 // 32 MiB — dual-core tuned
	argon2Threads = 1
	argon2KeyLen  = 32
	saltLen       = 16

	// maxConcurrentHashes caps parallel Argon2 work (≈1 per core).
	maxConcurrentHashes = 2
)

// hashSem is acquired for the duration of every hash/verify call.
var hashSem = make(chan struct{}, maxConcurrentHashes)

func acquireHashSlot() { hashSem <- struct{}{} }
func releaseHashSlot() { <-hashSem }

// HashPassword returns the PHC-encoded Argon2id hash of password.
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("password: salt: %w", err)
	}

	acquireHashSlot()
	defer releaseHashSlot()
	key := argon2.IDKey([]byte(password), salt, argon2Time, argon2Memory, argon2Threads, argon2KeyLen)

	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argon2Memory, argon2Time, argon2Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// VerifyPassword checks password against a stored PHC hash in constant time,
// using the parameters recorded in the hash itself (future-proof if the
// canonical tuning constants ever change).
func VerifyPassword(encoded, password string) bool {
	p, salt, key, err := parsePHC(encoded)
	if err != nil {
		return false
	}

	acquireHashSlot()
	defer releaseHashSlot()
	attempt := argon2.IDKey([]byte(password), salt, p.time, p.memory, uint8(p.threads), uint32(len(key)))
	return subtle.ConstantTimeCompare(attempt, key) == 1
}

// phcParams holds the m/t/p fields of a PHC hash string.
type phcParams struct {
	memory, time, threads uint32
}

func parsePHC(encoded string) (p phcParams, salt, key []byte, err error) {
	p = phcParams{memory: argon2Memory, time: argon2Time, threads: argon2Threads}
	parts := strings.Split(encoded, "$")
	// ["", "argon2id", "v=19", "m=…,t=…,p=…", salt, hash]
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return p, nil, nil, fmt.Errorf("password: malformed hash")
	}
	for _, field := range strings.Split(parts[3], ",") {
		kv := strings.SplitN(field, "=", 2)
		if len(kv) != 2 {
			return p, nil, nil, fmt.Errorf("password: malformed params")
		}
		n, convErr := strconv.ParseUint(kv[1], 10, 32)
		if convErr != nil {
			return p, nil, nil, fmt.Errorf("password: bad param %s", kv[0])
		}
		switch kv[0] {
		case "m":
			p.memory = uint32(n)
		case "t":
			p.time = uint32(n)
		case "p":
			p.threads = uint32(n)
		}
	}
	salt, err = base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return p, nil, nil, fmt.Errorf("password: bad salt encoding")
	}
	key, err = base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return p, nil, nil, fmt.Errorf("password: bad hash encoding")
	}
	return p, salt, key, nil
}
