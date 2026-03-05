package csp

import (
	"context"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

func Nonce(ctx context.Context) string {
	val, ok := ctx.Value(ctxkeys.NonceKey).(string)
	if !ok || val == "" {
		return ""
	}
	return val
}
