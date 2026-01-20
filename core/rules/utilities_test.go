package rules

//
//import (
//	"testing"
//
//	"github.com/iridiumgo/iridium/core/rules"
//)
//
//func TestAnyOfAndBail(t *testing.T) {
//	fail := func(msg string) rules.ValidationCallback[*testCtx] {
//		return func(_ *testCtx, _ []string) (bool, string) { return false, msg }
//	}
//	pass := func() rules.ValidationCallback[*testCtx] {
//		return func(_ *testCtx, _ []string) (bool, string) { return true, []string{} }
//	}
//
//	if ok, _ := rules.AnyOf[*testCtx](fail("x"), pass())(&testCtx{}, []string{"a"}); !ok {
//		t.Fatal("anyOf pass")
//	}
//	if ok, _ := rules.Bail[*testCtx](pass(), fail("x"), pass())(&testCtx{}, []string{"a"}); ok {
//		t.Fatal("bail should fail")
//	}
//}
//
//func TestPresenceAndProhibited(t *testing.T) {
//	if ok, _ := rules.Filled[*testCtx]()(&testCtx{}, []string{"x"}); !ok {
//		t.Fatal("filled pass")
//	}
//	if ok, _ := rules.Missing[*testCtx]()(&testCtx{}, []string{}); !ok {
//		t.Fatal("missing pass")
//	}
//	if ok, _ := rules.Nullable[*testCtx]()(&testCtx{}, []string{""}); !ok {
//		t.Fatal("nullable pass")
//	}
//	if ok, _ := rules.Present[*testCtx]()(&testCtx{}, []string{"x"}); !ok {
//		t.Fatal("present pass")
//	}
//	if ok, _ := rules.Prohibited[*testCtx]()(&testCtx{}, []string{}); !ok {
//		t.Fatal("prohibited pass")
//	}
//}
//
//func TestRequiredFamily(t *testing.T) {
//	if ok, _ := rules.RequiredRule[*testCtx]()(&testCtx{}, []string{"x"}); !ok {
//		t.Fatal("required pass")
//	}
//	ctx := &testCtx{fields: map[string][]string{"switch": {"on"}}}
//	if ok, _ := rules.RequiredIf[*testCtx]("switch", "on", getFieldAdapter[*testCtx](ctx.get))(
//		&testCtx{}, []string{"x"},
//	); !ok {
//		t.Fatal("required_if pass")
//	}
//	if ok, _ := rules.RequiredWith[*testCtx](
//		[]string{"dep"}, getFieldAdapter[*testCtx](
//			func(s string) ([]string, bool) {
//				if s == "dep" {
//					return []string{"1"}, true
//				}
//				return nil, false
//			},
//		),
//	)(&testCtx{}, []string{"x"}); !ok {
//		t.Fatal("required_with pass")
//	}
//	if ok, _ := rules.RequiredWithAll[*testCtx](
//		[]string{"a", "b"}, getFieldAdapter[*testCtx](
//			func(s string) ([]string, bool) {
//				return []string{"1"}, true
//			},
//		),
//	)(&testCtx{}, []string{"x"}); !ok {
//		t.Fatal("required_with_all pass")
//	}
//	if ok, _ := rules.RequiredWithout[*testCtx](
//		[]string{"missing"}, getFieldAdapter[*testCtx](func(string) ([]string, bool) { return nil, false }),
//	)(&testCtx{}, []string{"x"}); !ok {
//		t.Fatal("required_without pass")
//	}
//	if ok, _ := rules.RequiredWithoutAll[*testCtx](
//		[]string{"m1", "m2"}, getFieldAdapter[*testCtx](func(string) ([]string, bool) { return nil, false }),
//	)(&testCtx{}, []string{"x"}); !ok {
//		t.Fatal("required_without_all pass")
//	}
//}
//
//func TestSameAndProhibits(t *testing.T) {
//	ctx := &testCtx{fields: map[string][]string{"target": {"abc"}}}
//	if ok, _ := rules.SameField[*testCtx]("target", getFieldAdapter[*testCtx](ctx.get))(
//		&testCtx{}, []string{"abc"},
//	); !ok {
//		t.Fatal("same field pass")
//	}
//	ph := rules.Prohibits[*testCtx]("target", getFieldAdapter[*testCtx](ctx.get))
//	if ok, _ := ph(&testCtx{fields: map[string][]string{"target": {""}}}, []string{"x"}); !ok {
//		t.Fatal("prohibits pass")
//	}
//}
//
//func TestSometimes(t *testing.T) {
//	inner := func(_ *testCtx, v []string) (bool, string) {
//		if len(v) > 0 && v[0] == "ok" {
//			return true, []string{}
//		}
//		return false, "bad"
//	}
//	cb := rules.Sometimes[*testCtx](inner)
//	if ok, _ := cb(&testCtx{}, []string{}); !ok {
//		t.Fatal("sometimes pass on missing")
//	}
//	if ok, _ := cb(&testCtx{}, []string{"ok"}); !ok {
//		t.Fatal("sometimes run inner pass")
//	}
//	if ok, _ := cb(&testCtx{}, []string{"no"}); ok {
//		t.Fatal("sometimes run inner fail")
//	}
//}
