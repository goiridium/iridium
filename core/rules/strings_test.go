package rules

import (
	"testing"
)

func TestAlphaFamily(t *testing.T) {
	ctx := NewFieldContext()

	if err := Alpha().ValidationCallback(ctx, []string{"abc"}); err != nil {
		t.Fatal("alpha pass")
	}
	if err := AlphaDash().ValidationCallback(ctx, []string{"a-b_c"}); err != nil {
		t.Fatal("alpha-dash pass")
	}
	if err := AlphaNumeric().ValidationCallback(ctx, []string{"ab12"}); err != nil {
		t.Fatal("alnum pass")
	}
}

func TestRegex(t *testing.T) {
	ctx := NewFieldContext()
	rule := Regex(`^[A-Za-z-]+$`)

	if err := rule.ValidationCallback(ctx, []string{"alpha-beta"}); err != nil {
		t.Fatal("expected matching value to pass")
	}
	if err := rule.ValidationCallback(ctx, []string{"alpha_beta"}); err == nil {
		t.Fatal("expected underscore to fail")
	}
	if err := rule.ValidationCallback(ctx, []string{"alpha1"}); err == nil {
		t.Fatal("expected digit to fail")
	}
	if err := rule.ValidationCallback(ctx, []string{""}); err != nil {
		t.Fatal("expected empty value to be skipped")
	}
}

func TestRegexInvalidPatternFailsWithoutPanicking(t *testing.T) {
	ctx := NewFieldContext()
	rule := Regex(`[`)

	if err := rule.ValidationCallback(ctx, []string{"value"}); err == nil {
		t.Fatal("expected invalid pattern to fail validation")
	}
}

func TestAscii(t *testing.T) {
	ctx := NewFieldContext()
	rule := Ascii()

	if err := rule.ValidationCallback(ctx, []string{"Hello!"}); err != nil {
		t.Fatal("expected pass")
	}
	if err := rule.ValidationCallback(ctx, []string{"héllo"}); err == nil {
		t.Fatal("expected fail")
	}
}

func TestSame(t *testing.T) {
	ctxWithData := NewFieldContextWithData(map[string][]string{"password_confirmation": {"secret"}})
	rule := Same("password_confirmation")

	if err := rule.ValidationCallback(ctxWithData, []string{"secret"}); err != nil {
		t.Fatal("expected pass")
	}
	if err := rule.ValidationCallback(ctxWithData, []string{"wrong"}); err == nil {
		t.Fatal("expected fail")
	}
}

func TestStartsEnds(t *testing.T) {
	ctx := NewFieldContext()

	if err := StartsWith("pre", "start").ValidationCallback(ctx, []string{"prefix"}); err != nil {
		t.Fatal("startswith pass")
	}
	if err := DoesntStartWith("x").ValidationCallback(ctx, []string{"abc"}); err != nil {
		t.Fatal("doesntstart pass")
	}
	if err := EndsWith(".com").ValidationCallback(ctx, []string{"test.com"}); err != nil {
		t.Fatal("endswith pass")
	}
	if err := DoesntEndWith(".exe").ValidationCallback(ctx, []string{"test.com"}); err != nil {
		t.Fatal("doesntend pass")
	}
}

func TestEmailIPJSON(t *testing.T) {
	ctx := NewFieldContext()

	if err := Email().ValidationCallback(ctx, []string{"a@b.com"}); err != nil {
		t.Fatal("email pass")
	}
	if err := IPAddress().ValidationCallback(ctx, []string{"192.168.1.1", "2001:db8::1"}); err != nil {
		t.Fatal("ip pass")
	}
	if err := JSON().ValidationCallback(ctx, []string{`{"valid":true}`}); err != nil {
		t.Fatal("json pass")
	}
}

// Email accepted anything net/mail parses as an address, including the forms
// a mail header allows around it: a display name, angle brackets, a comment.
// The field then stored "Bob <bob@example.com>", which is not an address to
// send to or look a user up by, and which a browser's email input refuses.
func TestEmailRefusesDisplayNameForms(t *testing.T) {
	ctx := NewFieldContext()
	for _, value := range []string{
		"Bob <bob@example.com>",
		`"Bob" <bob@example.com>`,
		"<bob@example.com>",
		"bob@example.com (Bob)",
		" bob@example.com",
	} {
		if err := Email().ValidationCallback(ctx, []string{value}); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
	// A browser's email input accepts a domain without a dot (an intranet host).
	for _, value := range []string{"bob@example.com", "first.last+tag@mail.example.co.uk", "bob@localhost"} {
		if err := Email().ValidationCallback(ctx, []string{value}); err != nil {
			t.Errorf("refused %q: %v", value, err)
		}
	}
}

func TestIPAddressWithPort(t *testing.T) {
	ctx := NewFieldContext()
	rule := IPAddressWithPort()

	for _, value := range []string{"192.168.1.1:8080", "[2001:db8::1]:443"} {
		if err := rule.ValidationCallback(ctx, []string{value}); err != nil {
			t.Errorf("expected %q to pass: %v", value, err)
		}
	}

	for _, value := range []string{"192.168.1.1", "2001:db8::1", "192.168.1.1:not-a-port", "2001:db8::1:443"} {
		if err := rule.ValidationCallback(ctx, []string{value}); err == nil {
			t.Errorf("expected %q to fail", value)
		}
	}
}

func TestCasing(t *testing.T) {
	ctx := NewFieldContext()

	if err := Lowercase().ValidationCallback(ctx, []string{"lower"}); err != nil {
		t.Fatal("lower pass")
	}
	if err := Uppercase().ValidationCallback(ctx, []string{"UPPER"}); err != nil {
		t.Fatal("upper pass")
	}
}

func TestIn(t *testing.T) {
	ctx := NewFieldContext()
	rule := In([]string{"red", "blue"})

	if err := rule.ValidationCallback(ctx, []string{"red"}); err != nil {
		t.Fatal("in pass")
	}
	if err := rule.ValidationCallback(ctx, []string{"green"}); err == nil {
		t.Fatal("in fail")
	}
}

func TestEmptyValues(t *testing.T) {
	ctx := NewFieldContext()
	// Most rules skip empty values via 'if s == "" { continue }'
	if err := Email().ValidationCallback(ctx, []string{""}); err != nil {
		t.Fatal("should skip empty email")
	}
	if err := IPAddress().ValidationCallback(ctx, []string{""}); err != nil {
		t.Fatal("should skip empty IP")
	}
	if err := IPAddressWithPort().ValidationCallback(ctx, []string{""}); err != nil {
		t.Fatal("should skip empty IP with port")
	}
}
