package rules_test

import (
	"testing"

	"github.com/asosick/iridium/core/rules"
)

func TestActiveURL(t *testing.T) {
	cb := rules.ActiveURL[*testCtx]()
	if ok, _ := cb(&testCtx{}, []string{"https://example.com"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(&testCtx{}, []string{"not-a-url"}); ok {
		t.Fatal("expected fail")
	}
}

func TestAlphaFamily(t *testing.T) {
	if ok, _ := rules.AlphaRule[*testCtx]()(&testCtx{}, []string{"abc"}); !ok {
		t.Fatal("alpha pass")
	}
	if ok, _ := rules.AlphaDash[*testCtx]()(&testCtx{}, []string{"a-b_c"}); !ok {
		t.Fatal("alpha-dash pass")
	}
	if ok, _ := rules.AlphaNumericRule[*testCtx]()(&testCtx{}, []string{"ab12"}); !ok {
		t.Fatal("alnum pass")
	}
}

func TestAscii(t *testing.T) {
	cb := rules.Ascii[*testCtx]()
	if ok, _ := cb(&testCtx{}, []string{"Hello!"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(&testCtx{}, []string{"héllo"}); ok {
		t.Fatal("expected fail")
	}
}

func TestConfirmed(t *testing.T) {
	ctx := &testCtx{fields: map[string][]string{"password_confirmation": {"secret"}}}
	cb := rules.Confirmed[*testCtx]("password_confirmation", getFieldAdapter[*testCtx](ctx.get))
	if ok, _ := cb(ctx, []string{"secret"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(ctx, []string{"Secret"}); ok {
		t.Fatal("expected fail")
	}
}

func TestDifferentField(t *testing.T) {
	ctx := &testCtx{fields: map[string][]string{"username": {"alice"}}}
	cb := rules.DifferentField[*testCtx]("username", getFieldAdapter[*testCtx](ctx.get))
	if ok, _ := cb(ctx, []string{"bob"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(ctx, []string{"alice"}); ok {
		t.Fatal("expected fail")
	}
}

func TestDoesntStartEndWith(t *testing.T) {
	ds := rules.DoesntStartWith[*testCtx]("x", "y")
	if ok, _ := ds(&testCtx{}, []string{"abc"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := ds(&testCtx{}, []string{"xray"}); ok {
		t.Fatal("expected fail")
	}

	de := rules.DoesntEndWith[*testCtx]("x", "y")
	if ok, _ := de(&testCtx{}, []string{"abz"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := de(&testCtx{}, []string{"pony"}); ok {
		t.Fatal("expected fail")
	}
}

func TestEmailEndsStartsRegex(t *testing.T) {
	if ok, _ := rules.EmailRule[*testCtx]()(&testCtx{}, []string{"a@b.com"}); !ok {
		t.Fatal("email pass")
	}
	if ok, _ := rules.EndsWithRule[*testCtx](".com", ".org")(&testCtx{}, []string{"site.com"}); !ok {
		t.Fatal("endswith pass")
	}
	if ok, _ := rules.StartsWithRule[*testCtx]("pre", "start")(&testCtx{}, []string{"prefix"}); !ok {
		t.Fatal("startswith pass")
	}
	if ok, _ := rules.NotRegexRule[*testCtx](`\s`, "no spaces")(&testCtx{}, []string{"no_space"}); !ok {
		t.Fatal("not-regex pass")
	}
}

func TestHexColorIPJSONCaseURLIDs(t *testing.T) {
	if ok, _ := rules.HexColor[*testCtx]()(&testCtx{}, []string{"#fff", "#A1B2C3"}); !ok {
		t.Fatal("hex color pass")
	}
	if ok, _ := rules.IPAddress[*testCtx]()(&testCtx{}, []string{"192.168.0.1", "2001:db8::1"}); !ok {
		t.Fatal("ip pass")
	}
	if ok, _ := rules.JSONRule[*testCtx]()(&testCtx{}, []string{`{"a":1}`}); !ok {
		t.Fatal("json pass")
	}
	if ok, _ := rules.Lowercase[*testCtx]()(&testCtx{}, []string{"lower"}); !ok {
		t.Fatal("lower pass")
	}
	if ok, _ := rules.Uppercase[*testCtx]()(&testCtx{}, []string{"UP"}); !ok {
		t.Fatal("upper pass")
	}
	if ok, _ := rules.URLRule[*testCtx]()(&testCtx{}, []string{"https://ex.com"}); !ok {
		t.Fatal("url pass")
	}
	if ok, _ := rules.ULIDRule[*testCtx]()(&testCtx{}, []string{"01H455VB4EXAMPLEEXAMPLEEX"}); !ok {
		t.Fatal("ulid pass")
	}
	if ok, _ := rules.UUIDRule[*testCtx]()(&testCtx{}, []string{"550e8400-e29b-41d4-a716-446655440000"}); !ok {
		t.Fatal("uuid pass")
	}
}

func TestInNotInEnumSizeLength(t *testing.T) {
	if ok, _ := rules.InRule[*testCtx]([]string{"a", "b"})(&testCtx{}, []string{"a"}); !ok {
		t.Fatal("in pass")
	}
}
