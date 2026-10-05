package config

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

func setConfigPanic(appKey, encryptionKey string) (recovered any) {
	previous := Config
	defer func() {
		Config = previous
		recovered = recover()
	}()
	cfg := NewIridiumConfig()
	cfg.AppKey = appKey
	cfg.AppEncryptionKey = encryptionKey
	SetIridiumConfig(cfg)
	return nil
}

func encodedKey(length int) string {
	return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x5a}, length))
}

// AppKey signs every session cookie; a short one makes sessions forgeable,
// so the app refuses to start with it.
func TestSetIridiumConfigRefusesAShortAppKey(t *testing.T) {
	for _, length := range []int{1, 8, 16, 31} {
		recovered := setConfigPanic(encodedKey(length), encodedKey(32))
		message := fmt.Sprint(recovered)
		if recovered == nil || !strings.Contains(message, "app_key") || !strings.Contains(message, "openssl rand -base64 64") {
			t.Errorf("AppKey of %d bytes: panic %v, want a refusal that says how to generate a key", length, recovered)
		}
	}
	for _, length := range []int{32, 64} {
		if recovered := setConfigPanic(encodedKey(length), encodedKey(32)); recovered != nil {
			t.Errorf("AppKey of %d bytes was refused: %v", length, recovered)
		}
	}
	if recovered := setConfigPanic("not base64!", encodedKey(32)); recovered == nil {
		t.Error("an AppKey that is not base64 was accepted")
	}
}

// The encryption key must be the 32 bytes the form state cipher and the
// session cookies' AES-256 use, and the refusal says so.
func TestSetIridiumConfigRefusesAnEncryptionKeyOfTheWrongSize(t *testing.T) {
	for _, length := range []int{8, 16, 64} {
		recovered := setConfigPanic(encodedKey(64), encodedKey(length))
		if message := fmt.Sprint(recovered); recovered == nil || !strings.Contains(message, "app_encryption_key") || !strings.Contains(message, "openssl rand -base64 32") {
			t.Errorf("an encryption key of %d bytes: panic %v, want a refusal that says how to generate a key", length, recovered)
		}
	}
	if recovered := setConfigPanic(encodedKey(64), encodedKey(32)); recovered != nil {
		t.Errorf("an encryption key of 32 bytes was refused: %v", recovered)
	}
}
