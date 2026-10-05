package ctxkeys_test

import (
	"context"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

// The context keys were plain strings, so any package keeping a value under
// the text "ir-user" (or "ir-locale", ...) set and read Iridium's value. The
// keys have a type of their own now: a string key of the same text is
// another key.
func TestContextKeysDoNotCollideWithStringKeys(t *testing.T) {
	for text, key := range map[string]any{
		"ir-panel": ctxkeys.Panel, "ir-panelPath": ctxkeys.PanelPath, "ir-user": ctxkeys.User,
		"ir-locale": ctxkeys.Locale, "ir-csrf": ctxkeys.CSRF, "ir-nonce": ctxkeys.NonceKey,
		"ir-feid-override": ctxkeys.FEIDOverride, "ir-feid-resolved": ctxkeys.FEIDResolved,
	} {
		ctx := context.WithValue(context.Background(), text, "another package's value")
		if got := ctx.Value(key); got != nil {
			t.Errorf("the %q key read another package's value %v", text, got)
		}
		ctx = context.WithValue(ctx, key, "iridium's value")
		if got := ctx.Value(text); got != "another package's value" {
			t.Errorf("setting the %q key changed another package's value to %v", text, got)
		}
	}
}
