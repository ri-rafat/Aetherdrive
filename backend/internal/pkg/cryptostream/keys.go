// Package cryptostream provides zero-dependency, 64 KB chunked AES-256-GCM
// encryption at rest with per-file envelope keys. The master KEK comes from
// AETHER_MASTER_KEY (64-char hex) or {DATA_DIR}/.master.key (auto-generated
// on first boot with strict 0600 permissions).
package cryptostream

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// MasterKeySize is the KEK length in bytes (AES-256).
	MasterKeySize = 32
	// DEKSize is the per-file data encryption key length in bytes.
	DEKSize = 32
	// NoncePrefixSize is the per-file nonce prefix length in bytes.
	NoncePrefixSize = 4
	// MasterKeyEnv is the environment variable holding the 64-char hex KEK.
	MasterKeyEnv = "AETHER_MASTER_KEY"
	// MasterKeyFile is the key file name inside DATA_DIR.
	MasterKeyFile = ".master.key"
)

// KeyManager holds the loaded master KEK and wraps/unwraps per-file DEKs.
type KeyManager struct {
	key     []byte
	source  string // "env" | "file"
	keyPath string
}

// LoadKeyManager resolves the master KEK from AETHER_MASTER_KEY, otherwise
// from {dataDir}/.master.key (generating it atomically with 0600 on first
// boot). It never logs or returns the key material.
func LoadKeyManager(dataDir string) (*KeyManager, error) {
	if raw := strings.TrimSpace(os.Getenv(MasterKeyEnv)); raw != "" {
		key, err := decodeMasterKey(raw)
		if err != nil {
			return nil, fmt.Errorf("cryptostream: %s: %w", MasterKeyEnv, err)
		}
		return &KeyManager{key: key, source: "env", keyPath: filepath.Join(dataDir, MasterKeyFile)}, nil
	}
	path := filepath.Join(dataDir, MasterKeyFile)
	key, err := loadOrCreateKeyFile(path)
	if err != nil {
		return nil, err
	}
	return &KeyManager{key: key, source: "file", keyPath: path}, nil
}

func decodeMasterKey(raw string) ([]byte, error) {
	b, err := hex.DecodeString(strings.TrimSpace(raw))
	if err != nil || len(b) != MasterKeySize {
		return nil, errors.New("master key must be exactly 64 hex characters (32 bytes)")
	}
	return b, nil
}

func loadOrCreateKeyFile(path string) ([]byte, error) {
	if raw, err := os.ReadFile(path); err == nil {
		key, derr := decodeMasterKey(string(raw))
		if derr != nil {
			return nil, fmt.Errorf("cryptostream: master key file %s: %w", path, derr)
		}
		return key, nil
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("cryptostream: read master key file: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("cryptostream: create data dir: %w", err)
	}
	key := make([]byte, MasterKeySize)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("cryptostream: generate master key: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".master.key-*")
	if err != nil {
		return nil, fmt.Errorf("cryptostream: create temp key file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return nil, fmt.Errorf("cryptostream: chmod master key: %w", err)
	}
	if _, err := tmp.WriteString(hex.EncodeToString(key) + "\n"); err != nil {
		_ = tmp.Close()
		return nil, fmt.Errorf("cryptostream: write master key: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return nil, fmt.Errorf("cryptostream: sync master key: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return nil, fmt.Errorf("cryptostream: close master key: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return nil, fmt.Errorf("cryptostream: install master key: %w", err)
	}
	cleanup = false
	_ = os.Chmod(path, 0o600)
	return key, nil
}

// Loaded reports whether the manager holds a valid 32-byte KEK.
func (k *KeyManager) Loaded() bool { return k != nil && len(k.key) == MasterKeySize }

// KeySource is "env" or "file" (empty when the manager is nil).
func (k *KeyManager) KeySource() string {
	if k == nil {
		return ""
	}
	return k.source
}

// KeyFilePath returns the key file path (also set for env-sourced keys).
func (k *KeyManager) KeyFilePath() string {
	if k == nil {
		return ""
	}
	return k.keyPath
}

// KeyFileModeOK reports whether the key file has strict 0600 permissions.
// Env-sourced keys have no file to check and report true.
func (k *KeyManager) KeyFileModeOK() bool {
	if k == nil {
		return false
	}
	if k.source == "env" {
		return true
	}
	fi, err := os.Stat(k.keyPath)
	if err != nil {
		return false
	}
	return fi.Mode().Perm() == 0o600
}

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("cryptostream: key must be 32 bytes, got %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// WrapDEK encrypts a 32-byte DEK with the master KEK using AES-256-GCM.
// The 12-byte random nonce is prepended to the ciphertext and base64-encoded.
func (k *KeyManager) WrapDEK(dek []byte) (string, error) {
	if !k.Loaded() {
		return "", errors.New("cryptostream: master key not loaded")
	}
	if len(dek) != DEKSize {
		return "", fmt.Errorf("cryptostream: DEK must be %d bytes", DEKSize)
	}
	aead, err := newGCM(k.key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("cryptostream: generate wrap nonce: %w", err)
	}
	sealed := aead.Seal(nil, nonce, dek, nil)
	blob := make([]byte, 0, len(nonce)+len(sealed))
	blob = append(blob, nonce...)
	blob = append(blob, sealed...)
	return base64.StdEncoding.EncodeToString(blob), nil
}

// UnwrapDEK decrypts a wrapped DEK and returns the 32-byte key.
func (k *KeyManager) UnwrapDEK(wrapped string) ([]byte, error) {
	if !k.Loaded() {
		return nil, errors.New("cryptostream: master key not loaded")
	}
	blob, err := base64.StdEncoding.DecodeString(strings.TrimSpace(wrapped))
	if err != nil {
		return nil, fmt.Errorf("cryptostream: decode wrapped DEK: %w", err)
	}
	aead, err := newGCM(k.key)
	if err != nil {
		return nil, err
	}
	ns := aead.NonceSize()
	if len(blob) < ns+TagSize {
		return nil, errors.New("cryptostream: wrapped DEK is truncated")
	}
	nonce, ct := blob[:ns], blob[ns:]
	dek, err := aead.Open(nil, nonce, ct, nil)
	if err != nil {
		return nil, fmt.Errorf("cryptostream: unwrap DEK authentication failed: %w", err)
	}
	if len(dek) != DEKSize {
		return nil, fmt.Errorf("cryptostream: unwrapped DEK must be %d bytes", DEKSize)
	}
	return dek, nil
}

// GenerateFileMaterial creates a unique 32-byte DEK and 4-byte nonce prefix
// for one file and returns the KEK-wrapped DEK.
func (k *KeyManager) GenerateFileMaterial() (dek []byte, noncePrefix [4]byte, wrappedDEK string, err error) {
	dek = make([]byte, DEKSize)
	if _, err = rand.Read(dek); err != nil {
		return nil, noncePrefix, "", fmt.Errorf("cryptostream: generate DEK: %w", err)
	}
	if _, err = rand.Read(noncePrefix[:]); err != nil {
		return nil, noncePrefix, "", fmt.Errorf("cryptostream: generate nonce prefix: %w", err)
	}
	wrappedDEK, err = k.WrapDEK(dek)
	if err != nil {
		return nil, noncePrefix, "", err
	}
	return dek, noncePrefix, wrappedDEK, nil
}

// NoncePrefixToHex renders a 4-byte nonce prefix as 8 hex characters.
func NoncePrefixToHex(p [4]byte) string { return hex.EncodeToString(p[:]) }

// NoncePrefixFromHex parses an 8-char hex nonce prefix.
func NoncePrefixFromHex(s string) ([4]byte, error) {
	var p [4]byte
	b, err := hex.DecodeString(strings.TrimSpace(s))
	if err != nil || len(b) != NoncePrefixSize {
		return p, errors.New("cryptostream: nonce prefix must be 8 hex characters")
	}
	copy(p[:], b)
	return p, nil
}
