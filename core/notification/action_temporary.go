package notification

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxnotification"
)

type temporaryActionClaims struct {
	Key      string          `json:"key"`
	ActionID string          `json:"actionId"`
	Payload  json.RawMessage `json:"payload,omitempty"`
	UserID   string          `json:"userId,omitempty"`
	// Session is a digest of the anonymous session the token was sent to
	// (see sessionDigest), not the session: the token travels in the URL, and
	// carrying the session would make a logged token enough on its own.
	Session   string `json:"session,omitempty"`
	ToastID   string `json:"toastId"`
	ExpiresAt int64  `json:"expiresAt"`
}

func encodeTemporaryAction[T any](ctx *ctxnotification.Action[T], invocation ActionInvocation) (string, error) {
	lifetime := invocation.Lifetime
	if lifetime == 0 {
		lifetime = defaultTemporaryActionLifetime
	}
	if lifetime < 0 {
		return "", ErrNotificationActionInvalid
	}
	claims := temporaryActionClaims{
		Key:       invocation.Key,
		ActionID:  invocation.ID,
		Payload:   invocation.Payload,
		ToastID:   ctx.ToastID,
		ExpiresAt: time.Now().Add(lifetime).UnixMilli(),
	}
	if account, ok := ctx.User(); ok && account.GetID() != "" {
		claims.UserID = account.GetID()
	} else {
		claims.Session = sessionDigest(ctx.RecipientSessionID)
	}
	data, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	signature, err := signTemporaryAction(ctx.Config(), data)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data) + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// errNotificationActionExpired is a token that is as it was signed, and too
// old to use.
var errNotificationActionExpired = fmt.Errorf("%w: it has expired", ErrNotificationActionInvalid)

// decodeTemporaryAction reads a token signed with cfg's AppKey. The claims of
// an expired one come with errNotificationActionExpired.
func decodeTemporaryAction(cfg *config.IridiumConfig, token string) (temporaryActionClaims, error) {
	var claims temporaryActionClaims
	payloadPart, signaturePart, ok := strings.Cut(token, ".")
	if !ok || payloadPart == "" || signaturePart == "" {
		return claims, ErrNotificationActionInvalid
	}
	data, err := base64.RawURLEncoding.DecodeString(payloadPart)
	if err != nil {
		return claims, ErrNotificationActionInvalid
	}
	signature, err := base64.RawURLEncoding.DecodeString(signaturePart)
	if err != nil {
		return claims, ErrNotificationActionInvalid
	}
	expected, err := signTemporaryAction(cfg, data)
	if err != nil || !hmac.Equal(signature, expected) {
		return claims, ErrNotificationActionInvalid
	}
	if err := json.Unmarshal(data, &claims); err != nil {
		return claims, ErrNotificationActionInvalid
	}
	if claims.ExpiresAt <= time.Now().UnixMilli() {
		return claims, errNotificationActionExpired
	}
	return claims, nil
}

// sessionDigest names an anonymous session in a token without giving it away.
// The session is a random ID, so the digest can't be turned back into it.
func sessionDigest(sessionID string) string {
	if sessionID == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("iridium notification action session v1\x00" + sessionID))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// sentToSession reports whether the token was issued to the anonymous session.
func (claims temporaryActionClaims) sentToSession(sessionID string) bool {
	if claims.Session == "" || sessionID == "" {
		return false
	}
	return hmac.Equal([]byte(claims.Session), []byte(sessionDigest(sessionID)))
}

func signTemporaryAction(cfg *config.IridiumConfig, data []byte) ([]byte, error) {
	if cfg == nil || cfg.AppKey == "" {
		return nil, errors.New("notification actions require app_key configuration")
	}
	key, err := base64.StdEncoding.DecodeString(cfg.AppKey)
	if err != nil {
		return nil, errors.New("notification actions require a valid app_key")
	}
	// AppKey also signs the session cookies. Signing with a key derived for
	// this purpose keeps a signature made for one from ever checking out as
	// the other.
	derive := hmac.New(sha256.New, key)
	_, _ = derive.Write([]byte("iridium notification action token v1"))
	digest := hmac.New(sha256.New, derive.Sum(nil))
	_, _ = digest.Write(data)
	return digest.Sum(nil), nil
}
