// Small-secret sealing with the master KEK (AES-256-GCM, base64). Used to
// encrypt TOTP secrets at rest so a raw SQLite database leak never exposes
// authenticator seeds.
package cryptostream

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
)

// SealString encrypts a small UTF-8 secret with the master KEK.
func (k *KeyManager) SealString(plain string) (string, error) {
	if k == nil || !k.Loaded() {
		return "", errors.New("cryptostream: master key not loaded")
	}
	aead, err := newGCM(k.key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := aead.Seal(nil, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(append(nonce, sealed...)), nil
}

// OpenString decrypts a value produced by SealString.
func (k *KeyManager) OpenString(enc string) (string, error) {
	if k == nil || !k.Loaded() {
		return "", errors.New("cryptostream: master key not loaded")
	}
	blob, err := base64.StdEncoding.DecodeString(strings.TrimSpace(enc))
	if err != nil {
		return "", err
	}
	aead, err := newGCM(k.key)
	if err != nil {
		return "", err
	}
	ns := aead.NonceSize()
	if len(blob) < ns+TagSize {
		return "", errors.New("cryptostream: sealed secret truncated")
	}
	plain, err := aead.Open(nil, blob[:ns], blob[ns:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
