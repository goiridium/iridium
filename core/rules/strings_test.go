package rules

import (
	"testing"
)

func TestAlphaFamily(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := Alpha().ValidationCallback(ctx, []string{"abc"}); !ok {
		t.Fatal("alpha pass")
	}
	if ok, _ := AlphaDash().ValidationCallback(ctx, []string{"a-b_c"}); !ok {
		t.Fatal("alpha-dash pass")
	}
	if ok, _ := AlphaNumeric().ValidationCallback(ctx, []string{"ab12"}); !ok {
		t.Fatal("alnum pass")
	}
}

func TestAscii(t *testing.T) {
	ctx := NewFieldContext()
	rule := Ascii()

	if ok, _ := rule.ValidationCallback(ctx, []string{"Hello!"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := rule.ValidationCallback(ctx, []string{"héllo"}); ok {
		t.Fatal("expected fail")
	}
}

func TestSame(t *testing.T) {
	ctxWithData := NewFieldContextWithData(map[string][]string{"password_confirmation": {"secret"}})
	rule := Same("password_confirmation")

	if ok, _ := rule.ValidationCallback(ctxWithData, []string{"secret"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := rule.ValidationCallback(ctxWithData, []string{"wrong"}); ok {
		t.Fatal("expected fail")
	}
}

func TestStartsEnds(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := StartsWith("pre", "start").ValidationCallback(ctx, []string{"prefix"}); !ok {
		t.Fatal("startswith pass")
	}
	if ok, _ := DoesntStartWith("x").ValidationCallback(ctx, []string{"abc"}); !ok {
		t.Fatal("doesntstart pass")
	}
	if ok, _ := EndsWith(".com").ValidationCallback(ctx, []string{"test.com"}); !ok {
		t.Fatal("endswith pass")
	}
	if ok, _ := DoesntEndWith(".exe").ValidationCallback(ctx, []string{"test.com"}); !ok {
		t.Fatal("doesntend pass")
	}
}

func TestEmailIPJson(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := Email().ValidationCallback(ctx, []string{"a@b.com"}); !ok {
		t.Fatal("email pass")
	}
	if ok, _ := IPAddress().ValidationCallback(ctx, []string{"192.168.1.1", "2001:db8::1"}); !ok {
		t.Fatal("ip pass")
	}
	if ok, _ := Json().ValidationCallback(ctx, []string{`{"valid":true}`}); !ok {
		t.Fatal("json pass")
	}
}

func TestCasing(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := Lowercase().ValidationCallback(ctx, []string{"lower"}); !ok {
		t.Fatal("lower pass")
	}
	if ok, _ := Uppercase().ValidationCallback(ctx, []string{"UPPER"}); !ok {
		t.Fatal("upper pass")
	}
}

func TestIn(t *testing.T) {
	ctx := NewFieldContext()
	rule := In([]string{"red", "blue"})

	if ok, _ := rule.ValidationCallback(ctx, []string{"red"}); !ok {
		t.Fatal("in pass")
	}
	if ok, _ := rule.ValidationCallback(ctx, []string{"green"}); ok {
		t.Fatal("in fail")
	}
}

func TestEmptyValues(t *testing.T) {
	ctx := NewFieldContext()
	// Most rules skip empty values via 'if s == "" { continue }'
	if ok, _ := Email().ValidationCallback(ctx, []string{""}); !ok {
		t.Fatal("should skip empty email")
	}
	if ok, _ := IPAddress().ValidationCallback(ctx, []string{""}); !ok {
		t.Fatal("should skip empty IP")
	}
}
