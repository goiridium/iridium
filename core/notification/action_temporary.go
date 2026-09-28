package notification

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxNotification"
)

type temporaryActionClaims struct {
	Key       string          `json:"key"`
	ActionID  string          `json:"actionId"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	UserID    uint            `json:"userId,omitempty"`
	SessionID string          `json:"sessionId,omitempty"`
	ToastID   string          `json:"toastId"`
	ExpiresAt int64           `json:"expiresAt"`
}

func encodeTemporaryAction[T any](ctx *ctxNotification.Action[T], invocation ActionInvocation) (string, error) {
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
	if account := ctx.UserPtr(); account != nil && account.GetID() != 0 {
		claims.UserID = account.GetID()
	} else {
		claims.SessionID = ctx.RecipientSessionID
	}
	data, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	signature, err := signTemporaryAction(data)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data) + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

func decodeTemporaryAction(token string) (temporaryActionClaims, error) {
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
	expected, err := signTemporaryAction(data)
	if err != nil || !hmac.Equal(signature, expected) {
		return claims, ErrNotificationActionInvalid
	}
	if err := json.Unmarshal(data, &claims); err != nil || claims.ExpiresAt <= time.Now().UnixMilli() {
		return claims, ErrNotificationActionInvalid
	}
	return claims, nil
}

func signTemporaryAction(data []byte) ([]byte, error) {
	if config.Config == nil || config.Config.AppKey == "" {
		return nil, errors.New("notification actions require app_key configuration")
	}
	key, err := base64.StdEncoding.DecodeString(config.Config.AppKey)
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
