package util_test

import (
	"net/http"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/util"
)

// Dummy context to satisfy context.CustomContext
type dummyCtx struct{}

func (dummyCtx) GetWriter() http.ResponseWriter { return nil }
func (dummyCtx) GetRequest() *http.Request      { return nil }
func (dummyCtx) GetPanelPath() string           { return "" }
func (dummyCtx) User() (auth.IUser, bool)       { return nil, false }
func (dummyCtx) UserPtr() auth.IUser            { return nil }

func TestSetFieldValue_Static(t *testing.T) {
	var r util.Resolvable[dummyCtx, int]

	util.SetFieldValue(&r, 42)

	if !r.IsStatic {
		t.Fatalf("expected IsStatic = true")
	}
	if v := r.GetStatic(); v != 42 {
		t.Fatalf("expected static value 42, got %v", v)
	}
	if v := r.Get(dummyCtx{}); v != 42 {
		t.Fatalf("expected Get() to return static value 42, got %v", v)
	}
}

func TestSetFieldValue_Resolver(t *testing.T) {
	var r util.Resolvable[dummyCtx, string]

	resolver := func(ctx dummyCtx) string {
		return "hello"
	}

	util.SetFieldValue(&r, resolver)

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
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic for invalid type, got none")
		}
	}()

	var r util.Resolvable[dummyCtx, int]

	// Pass invalid type (string cannot be assigned to int)
	util.SetFieldValue(&r, "not an int")

	t.Fatalf("expected panic, but SetFieldValue returned normally")
}
