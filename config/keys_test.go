package config

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

// validationError is what Validate reports for a config with these keys.
func validationError(appKey, encryptionKey string) error {
	cfg := New()
	cfg.AppKey = appKey
	cfg.AppEncryptionKey = encryptionKey
	return cfg.Validate()
}

func encodedKey(length int) string {
	return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x5a}, length))
}

// AppKey signs every session cookie; a short one makes sessions forgeable,
// so the app refuses to start with it.
func TestValidateRefusesAShortAppKey(t *testing.T) {
	for _, length := range []int{1, 8, 16, 31} {
		err := validationError(encodedKey(length), encodedKey(32))
		message := fmt.Sprint(err)
		if err == nil || !strings.Contains(message, "app_key") || !strings.Contains(message, "openssl rand -base64 64") {
			t.Errorf("AppKey of %d bytes: error %v, want a refusal that says how to generate a key", length, err)
		}
	}
	for _, length := range []int{32, 64} {
		if err := validationError(encodedKey(length), encodedKey(32)); err != nil {
			t.Errorf("AppKey of %d bytes was refused: %v", length, err)
		}
	}
	if err := validationError("not base64!", encodedKey(32)); err == nil {
		t.Error("an AppKey that is not base64 was accepted")
	}
}

// The encryption key must be the 32 bytes the form state cipher and the
// session cookies' AES-256 use, and the refusal says so.
func TestValidateRefusesAnEncryptionKeyOfTheWrongSize(t *testing.T) {
	for _, length := range []int{8, 16, 64} {
		err := validationError(encodedKey(64), encodedKey(length))
		if message := fmt.Sprint(err); err == nil || !strings.Contains(message, "app_encryption_key") || !strings.Contains(message, "openssl rand -base64 32") {
			t.Errorf("an encryption key of %d bytes: error %v, want a refusal that says how to generate a key", length, err)
		}
	}
	if err := validationError(encodedKey(64), encodedKey(32)); err != nil {
		t.Errorf("an encryption key of 32 bytes was refused: %v", err)
	}
}
