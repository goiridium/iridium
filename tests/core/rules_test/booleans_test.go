package rules_test

import (
	"testing"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/rules"
)

type testCtx struct {
	context.Context
	fields map[string][]string
}

func (c *testCtx) get(field string) ([]string, bool) {
	if c.fields == nil {
		return nil, false
	}
	v, ok := c.fields[field]
	return v, ok
}

func getFieldAdapter[Ctx context.CustomContext](fn func(string) ([]string, bool)) rules.GetField[Ctx] {
	return func(_ Ctx, path string) ([]string, bool) { return fn(path) }
}

func TestAccepted(t *testing.T) {
	cb := rules.Accepted[*testCtx]()
	ok, _ := cb(&testCtx{}, []string{"yes"})
	if !ok {
		t.Fatal("expected accepted")
	}
	ok, _ = cb(&testCtx{}, []string{"no"})
	if ok {
		t.Fatal("expected not accepted")
	}
}

func TestAcceptedIf(t *testing.T) {
	ctx := &testCtx{fields: map[string][]string{"tos": {"required"}}}
	cb := rules.AcceptedIf[*testCtx]("tos", "required", getFieldAdapter[*testCtx](ctx.get))
	ok, _ := cb(ctx, []string{"on"})
	if !ok {
		t.Fatal("expected pass")
	}
	ok, _ = cb(ctx, []string{"off"})
	if ok {
		t.Fatal("expected fail")
	}
}

func TestBooleanRule(t *testing.T) {
	cb := rules.BooleanRule[*testCtx]()
	if ok, _ := cb(&testCtx{}, []string{"true", "0", "OFF"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(&testCtx{}, []string{"yep"}); ok {
		t.Fatal("expected fail")
	}
}

func TestDeclined(t *testing.T) {
	cb := rules.Declined[*testCtx]()
	if ok, _ := cb(&testCtx{}, []string{"no"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(&testCtx{}, []string{"yes"}); ok {
		t.Fatal("expected fail")
	}
}

func TestDeclinedIf(t *testing.T) {
	ctx := &testCtx{fields: map[string][]string{"close": {"now"}}}
	cb := rules.DeclinedIf[*testCtx]("close", "now", getFieldAdapter[*testCtx](ctx.get))
	if ok, _ := cb(ctx, []string{"off"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(ctx, []string{"on"}); ok {
		t.Fatal("expected fail")
	}
}
