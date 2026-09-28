package notification

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/config"
)

// AppKey also signs the session cookies, so a notification action token must
// not be signed with it directly: a token whose signature is a bare
// HMAC-SHA256 under AppKey is refused, and one the package issues is accepted.
func TestTemporaryActionTokensAreSignedWithTheirOwnKey(t *testing.T) {
	previous := config.Config
	t.Cleanup(func() { config.Config = previous })
	config.Config = config.NewIridiumConfig()
	appKey := []byte("01234567890123456789012345678901")
	config.Config.AppKey = base64.StdEncoding.EncodeToString(appKey)

	data, err := json.Marshal(temporaryActionClaims{Key: "approve", ActionID: "a1", UserID: 7, ToastID: "t", ExpiresAt: time.Now().Add(time.Hour).UnixMilli()})
	if err != nil {
		t.Fatal(err)
	}
	bare := hmac.New(sha256.New, appKey)
	bare.Write(data)
	forged := base64.RawURLEncoding.EncodeToString(data) + "." + base64.RawURLEncoding.EncodeToString(bare.Sum(nil))
	if _, err := decodeTemporaryAction(forged); err == nil {
		t.Fatal("a token signed with the bare AppKey was accepted")
	}

	signature, err := signTemporaryAction(data)
	if err != nil {
		t.Fatal(err)
	}
	issued := base64.RawURLEncoding.EncodeToString(data) + "." + base64.RawURLEncoding.EncodeToString(signature)
	if claims, err := decodeTemporaryAction(issued); err != nil || claims.UserID != 7 {
		t.Fatalf("an issued token was refused: %v", err)
	}
}
