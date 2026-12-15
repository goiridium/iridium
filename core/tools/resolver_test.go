package tools_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/tools"
)

// Dummy context to satisfy context.CustomContext
type dummyCtx struct{}

func (c dummyCtx) AnonSession() string {
	return ""
}

func (dummyCtx) GetWriter() http.ResponseWriter { return nil }
func (dummyCtx) GetRequest() *http.Request      { return nil }
func (dummyCtx) PanelPath() string              { return "" }
func (dummyCtx) Param(string) string            { return "" }
func (dummyCtx) IntParam(name string, minValue, maxValue int) (int, error) {
	ctx := ctxbase.NewContext(nil, nil)
	return ctx.IntParam(name, minValue, maxValue)
}
func (dummyCtx) User() (user.IUser, bool) { return nil, false }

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

	resolver := func(ctx dummyCtx) (string, error) {
		return "hello", nil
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
	previous := logger.Asserts()
	logger.SetAsserts(true)
	t.Cleanup(func() { logger.SetAsserts(previous) })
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

// trackedContext is a context whose request records callback errors.
func trackedContext() *ctxbase.Context {
	request := callbackerr.Request(httptest.NewRequest(http.MethodGet, "/", nil))
	ctx := ctxbase.NewContext(request, nil)
	return &ctx
}

// labelFn is a setter, as a builder's LabelFn is, so the error its callback
// returns is named after it.
func labelFn(r *tools.Resolvable[*ctxbase.Context, string], fn func(ctx *ctxbase.Context) (string, error)) {
	tools.SetFieldValue(r, fn)
}

// A callback's error fails the request: Get answers the zero value, the
// request records the error named by its setter, and the callbacks resolved
// after it don't run.
func TestCallbackErrorFailsTheRequest(t *testing.T) {
	ctx := trackedContext()
	failure := errors.New("database is down")

	var label tools.Resolvable[*ctxbase.Context, string]
	labelFn(&label, func(*ctxbase.Context) (string, error) { return "Reference", failure })
	if got := label.Get(ctx); got != "" {
		t.Fatalf("Get = %q, want the zero value", got)
	}
	err := callbackerr.Err(ctx.Request.Context())
	if !errors.Is(err, failure) || !strings.HasPrefix(err.Error(), "labelFn: ") {
		t.Fatalf("recorded %v; want the callback's error named by its setter", err)
	}

	ran := false
	var later tools.Resolvable[*ctxbase.Context, bool]
	tools.SetFieldValue(&later, func(*ctxbase.Context) (bool, error) { ran = true; return true, nil })
	if later.Get(ctx) || ran {
		t.Fatal("a callback after the failure ran")
	}
}

// A callback that fails where no request records callback errors panics
// rather than leave its zero value to be shown or acted on.
func TestCallbackErrorWithoutATrackedRequestPanics(t *testing.T) {
	var label tools.Resolvable[dummyCtx, string]
	tools.SetFieldValue(&label, func(dummyCtx) (string, error) { return "", errors.New("no") })
	defer func() {
		if recover() == nil {
			t.Fatal("expected a panic")
		}
	}()
	label.Get(dummyCtx{})
}

// haltError stops the request on purpose, as a form's ctx.Halt does.
type haltError struct{}

func (haltError) Error() string { return "halted" }
func (haltError) Halts() bool   { return true }

// A halt is left to the code that raised it: it doesn't fail the request.
func TestCallbackHaltIsNotRecorded(t *testing.T) {
	ctx := trackedContext()
	var label tools.Resolvable[*ctxbase.Context, string]
	tools.SetFieldValue(&label, func(*ctxbase.Context) (string, error) { return "", haltError{} })
	label.Get(ctx)
	if err := callbackerr.Err(ctx.Request.Context()); err != nil {
		t.Fatalf("recorded %v; a halt fails nothing", err)
	}
}

// Iridium's own callbacks, which cannot fail, keep their shape.
func TestSetFieldValueTakesACallbackThatCannotFail(t *testing.T) {
	var r tools.Resolvable[dummyCtx, int]
	tools.SetFieldValue(&r, func(dummyCtx) int { return 7 })
	if got := r.Get(dummyCtx{}); got != 7 {
		t.Fatalf("Get = %d, want 7", got)
	}
}
