package crypto_test

import (
	"bytes"
	"testing"

	"github.com/syncenv/pkg/crypto"
)

func TestDeriveKey(t *testing.T) {
	passphrase := []byte("my-super-secret-passphrase")
	salt, err := crypto.GenerateSalt()
	if err != nil {
		t.Fatalf("failed to generate salt: %v", err)
	}

	key1 := crypto.DeriveKey(passphrase, salt)
	if len(key1) != 32 { // AES-256 requires 32-byte key
		t.Errorf("expected key length 32, got %d", len(key1))
	}

	key2 := crypto.DeriveKey(passphrase, salt)
	if !bytes.Equal(key1, key2) {
		t.Errorf("DeriveKey is not deterministic for same salt and passphrase")
	}

	salt2, _ := crypto.GenerateSalt()
	key3 := crypto.DeriveKey(passphrase, salt2)
	if bytes.Equal(key1, key3) {
		t.Errorf("DeriveKey should produce different keys for different salts")
	}
}

func TestEncryptDecrypt(t *testing.T) {
	passphrase := []byte("another-secret")
	salt, _ := crypto.GenerateSalt()
	key := crypto.DeriveKey(passphrase, salt)

	plaintext := []byte("this is some sensitive environment data")

	// Test Encrypt
	ciphertext, err := crypto.Encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}
	if len(ciphertext) == 0 {
		t.Fatal("ciphertext is empty")
	}
	if bytes.Equal(plaintext, ciphertext) {
		t.Fatal("ciphertext should not match plaintext")
	}

	// Test Decrypt
	decrypted, err := crypto.Decrypt(ciphertext, key)
	if err != nil {
		t.Fatalf("decryption failed: %v", err)
	}
	if !bytes.Equal(plaintext, decrypted) {
		t.Errorf("expected decrypted text %q, got %q", plaintext, decrypted)
	}
}

func TestDecryptWithWrongKey(t *testing.T) {
	salt, _ := crypto.GenerateSalt()
	key1 := crypto.DeriveKey([]byte("pass1"), salt)
	key2 := crypto.DeriveKey([]byte("pass2"), salt)

	plaintext := []byte("secret")
	ciphertext, err := crypto.Encrypt(plaintext, key1)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	_, err = crypto.Decrypt(ciphertext, key2)
	if err == nil {
		t.Fatal("expected decryption to fail with wrong key")
	}
}

func TestEncryptEmptyData(t *testing.T) {
	salt, _ := crypto.GenerateSalt()
	key := crypto.DeriveKey([]byte("pass"), salt)

	plaintext := []byte("")
	ciphertext, err := crypto.Encrypt(plaintext, key)
	if err != nil {
		t.Fatalf("encryption failed for empty data: %v", err)
	}

	decrypted, err := crypto.Decrypt(ciphertext, key)
	if err != nil {
		t.Fatalf("decryption failed for empty data: %v", err)
	}

	if !bytes.Equal(plaintext, decrypted) {
		t.Errorf("expected empty decrypted text, got %q", decrypted)
	}
}

func TestInvalidKeySize(t *testing.T) {
	plaintext := []byte("test")
	invalidKey := []byte("short") // Not 32 bytes

	_, err := crypto.Encrypt(plaintext, invalidKey)
	if err == nil {
		t.Fatal("expected encryption to fail with invalid key size")
	}

	_, err = crypto.Decrypt([]byte("some-data"), invalidKey)
	if err == nil {
		t.Fatal("expected decryption to fail with invalid key size")
	}
}

func TestShortCiphertext(t *testing.T) {
	salt, _ := crypto.GenerateSalt()
	key := crypto.DeriveKey([]byte("pass"), salt)

	// nonce size for GCM is 12. So length < 12 should fail.
	shortData := []byte("too-short")

	_, err := crypto.Decrypt(shortData, key)
	if err == nil {
		t.Fatal("expected decryption to fail with too short ciphertext")
	}
}
