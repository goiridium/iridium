package rules_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/rules"
)

func TestArrayBasics(t *testing.T) {
	if ok, _ := rules.ArrayBetween[*testCtx](1, 2)(&testCtx{}, []string{"a", "b"}); !ok {
		t.Fatal("array between pass")
	}
	if ok, _ := rules.ArrayContains[*testCtx]("x")(&testCtx{}, []string{"a", "x"}); !ok {
		t.Fatal("array contains pass")
	}
	if ok, _ := rules.ArrayDoesntContain[*testCtx]("x")(&testCtx{}, []string{"a", "b"}); !ok {
		t.Fatal("array doesnt contain pass")
	}
	if ok, _ := rules.ArrayDistinct[*testCtx]()(&testCtx{}, []string{"a", "b"}); !ok {
		t.Fatal("array distinct pass")
	}
}

func TestInArray(t *testing.T) {
	ctx := &testCtx{fields: map[string][]string{"allowed": {"a", "b"}}}
	cb := rules.InArray[*testCtx]("allowed", getFieldAdapter[*testCtx](ctx.get))
	if ok, _ := cb(ctx, []string{"a"}); !ok {
		t.Fatal("in array pass")
	}
	cb2 := rules.InArrayKeys[*testCtx]("allowed", getFieldAdapter[*testCtx](ctx.get))
	if ok, _ := cb2(ctx, []string{"a"}); !ok {
		t.Fatal("in array keys pass")
	}
}

func TestArrayLimits(t *testing.T) {
	if ok, _ := rules.ArrayMax[*testCtx](2)(&testCtx{}, []string{"x", "y"}); !ok {
		t.Fatal("array max pass")
	}
	if ok, _ := rules.ArrayMin[*testCtx](1)(&testCtx{}, []string{"x"}); !ok {
		t.Fatal("array min pass")
	}
	if ok, _ := rules.ArraySize[*testCtx](2)(&testCtx{}, []string{"x", "y"}); !ok {
		t.Fatal("array size pass")
	}
}
