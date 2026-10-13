package tools_test

import (
	"net/http"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/tools"
)

// Dummy context to satisfy context.CustomContext
type dummyCtx struct{}

func (c dummyCtx) GetAnonSession() string {
	return ""
}

func (dummyCtx) GetWriter() http.ResponseWriter { return nil }
func (dummyCtx) GetRequest() *http.Request      { return nil }
func (dummyCtx) GetPanelPath() string           { return "" }
func (dummyCtx) GetRouteValue(string) string    { return "" }
func (dummyCtx) Param(string) string            { return "" }
func (dummyCtx) IntParam(name string, minValue, maxValue int) (int, error) {
	ctx := iridiumContext.NewContext(nil, nil)
	return ctx.IntParam(name, minValue, maxValue)
}
func (dummyCtx) User() (user.IUser, bool) { return nil, false }
func (dummyCtx) UserPtr() user.IUser      { return nil }

func TestSetFieldValue_Static(t *testing.T) {
	var r tools.Resolvable[dummyCtx, int]

	tools.SetFieldValue(&r, 42)

	if !r.IsStatic {
		t.Fatalf("expected IsStatic = true")
	}
	if v := r.GetStatic(); v != 42 {
		t.Fatalf("expected static value 42, got %v", v)
	}
	if v := r.Get(dummyCtx{}); v != 42 {
		t.Fatalf("expected get() to return static value 42, got %v", v)
	}
}

func TestSetFieldValue_Resolver(t *testing.T) {
	var r tools.Resolvable[dummyCtx, string]

	resolver := func(ctx dummyCtx) string {
		return "hello"
	}

	tools.SetFieldValue(&r, resolver)

	if r.IsStatic {
		t.Fatalf("expected IsStatic = false for resolver")
	}
	if r.Resolver == nil {
		t.Fatalf("expected Resolver to be set")
	}

	if v := r.Get(dummyCtx{}); v != "hello" {
		t.Fatalf("expected resolver to return 'hello', got %v", v)
	}
}

func TestSetFieldValue_InvalidType_Panics(t *testing.T) {
	// The bad value asserts, which panics while internal asserts are on (in development).
	previous := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = true
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic for invalid type, got none")
		}
	}()

	var r tools.Resolvable[dummyCtx, int]

	// Pass invalid type (string cannot be assigned to int)
	tools.SetFieldValue(&r, "not an int")

	t.Fatalf("expected panic, but SetFieldValue returned normally")
}
