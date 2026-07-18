package crypto

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"

	"golang.org/x/crypto/argon2"
)

const (
	saltSize   = 16
	keySize    = 32
	timeCost   = 1
	memoryCost = 64 * 1024
	threads    = 4
)

// GenerateSalt creates a cryptographically secure random salt.
func GenerateSalt() ([]byte, error) {
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}
	return salt, nil
}

// DeriveKey derives a 32-byte key from the passphrase and salt using Argon2id.
// It returns a new byte slice to maintain immutability.
func DeriveKey(passphrase, salt []byte) []byte {
	return argon2.IDKey(passphrase, salt, timeCost, memoryCost, threads, keySize)
}

// Encrypt encrypts plaintext using AES-GCM-256 with the provided key.
// It generates a new nonce and prepends it to the ciphertext.
func Encrypt(plaintext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Encrypt and authenticate the plaintext
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write(plaintext); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	compressed := b.Bytes()

	ciphertext := aesgcm.Seal(nil, nonce, compressed, nil)

	// Combine nonce and ciphertext in a new slice
	result := make([]byte, len(nonce)+len(ciphertext))
	copy(result, nonce)
	copy(result[len(nonce):], ciphertext)

	return result, nil
}

// Decrypt decrypts the ciphertext using AES-GCM-256 with the provided key.
// It expects the nonce to be prepended to the ciphertext.
func Decrypt(data, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := aesgcm.NonceSize()
	if len(data) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]

	plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	r, err := gzip.NewReader(bytes.NewReader(plaintext))
	if err != nil {
		// Fallback for backwards compatibility with uncompressed data
		return plaintext, nil
	}
	defer r.Close()

	decompressed, err := io.ReadAll(r)
	if err != nil {
		return plaintext, nil
	}

	return decompressed, nil
}
