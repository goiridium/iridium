package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
)

func TestAlphaFamily(t *testing.T) {
	ctx := NewFieldContext()

	if err := Alpha().ValidationCallback(ctx.Rule(), []string{"abc"}); err != nil {
		t.Fatal("alpha pass")
	}
	if err := AlphaDash().ValidationCallback(ctx.Rule(), []string{"a-b_c"}); err != nil {
		t.Fatal("alpha-dash pass")
	}
	if err := AlphaNumeric().ValidationCallback(ctx.Rule(), []string{"ab12"}); err != nil {
		t.Fatal("alnum pass")
	}
}

func TestRegex(t *testing.T) {
	ctx := NewFieldContext()
	rule := Regex(`^[A-Za-z-]+$`)

	if err := rule.ValidationCallback(ctx.Rule(), []string{"alpha-beta"}); err != nil {
		t.Fatal("expected matching value to pass")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"alpha_beta"}); err == nil {
		t.Fatal("expected underscore to fail")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"alpha1"}); err == nil {
		t.Fatal("expected digit to fail")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{""}); err != nil {
		t.Fatal("expected empty value to be skipped")
	}
}

func TestRegexInvalidPatternFailsWithoutPanicking(t *testing.T) {
	ctx := NewFieldContext()
	rule := Regex(`[`)

	if err := rule.ValidationCallback(ctx.Rule(), []string{"value"}); err == nil {
		t.Fatal("expected invalid pattern to fail validation")
	}
}

// There was no rule for a format a value must not have. NotRegex is the
// reverse of Regex, with its own message.
func TestNotRegex(t *testing.T) {
	ctx := NewFieldContext()
	rule := NotRegex(`(?i)admin`)
	if err := rule.ValidationCallback(ctx.Rule(), []string{"editor"}); err != nil {
		t.Fatalf("a value without the pattern failed: %v", err)
	}
	err := rule.ValidationCallback(ctx.Rule(), []string{"editor", "Site Admin"})
	if err == nil || err.Error() != i18n.T(ctx, "validation.not_regex") {
		t.Fatalf("a value with the pattern gave %v, want the not_regex message", err)
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{""}); err != nil {
		t.Fatal("expected empty value to be skipped")
	}
	if err := NotRegex(`[`).ValidationCallback(ctx.Rule(), []string{"value"}); err == nil {
		t.Fatal("an invalid pattern accepted a value")
	}
	dynamic := NotRegexFn(func(ctxrules.ICtxRule) (string, bool) { return `^[0-9]+$`, true })
	if err := dynamic.ValidationCallback(ctx.Rule(), []string{"123"}); err == nil {
		t.Fatal("the dynamic rule accepted a value matching its pattern")
	}
	off := NotRegexFn(func(ctxrules.ICtxRule) (string, bool) { return `^[0-9]+$`, false })
	if err := off.ValidationCallback(ctx.Rule(), []string{"123"}); err != nil {
		t.Fatal("a dynamic rule that doesn't run failed a value")
	}
}

type capturingLogger struct{ errors []string }

func (l *capturingLogger) Debug(string, ...any) {}
func (l *capturingLogger) Info(string, ...any)  {}
func (l *capturingLogger) Warn(string, ...any)  {}
func (l *capturingLogger) Error(msg string, args ...any) {
	l.errors = append(l.errors, fmt.Sprintf(msg, args...))
}

// An invalid pattern made every non-empty value fail with the generic "does
// not match" message and said nothing about why. It is now logged, once.
func TestRegexLogsAnInvalidPattern(t *testing.T) {
	previous := logger.Log
	captured := &capturingLogger{}
	logger.SetLogger(captured)
	t.Cleanup(func() { logger.SetLogger(previous) })
	previousLevel := logger.GetLevel()
	logger.SetLevel(config.LogLevelDebug)
	t.Cleanup(func() { logger.SetLevel(previousLevel) })
	ctx := NewFieldContext()

	static := Regex(`[0-9`)
	dynamic := RegexFn(func(ctxrules.ICtxRule) (string, bool) { return `(a`, true })
	for range 2 {
		if err := static.ValidationCallback(ctx.Rule(), []string{"1"}); err == nil {
			t.Fatal("an invalid static pattern accepted a value")
		}
		if err := dynamic.ValidationCallback(ctx.Rule(), []string{"a"}); err == nil {
			t.Fatal("an invalid dynamic pattern accepted a value")
		}
	}
	if len(captured.errors) != 2 || !strings.Contains(captured.errors[0], "[0-9") || !strings.Contains(captured.errors[1], "(a") {
		t.Fatalf("logged %q; want each invalid pattern logged once", captured.errors)
	}

	captured.errors = nil
	_ = Regex(`^[0-9]+$`).ValidationCallback(ctx.Rule(), []string{"1"})
	if len(captured.errors) != 0 {
		t.Fatalf("a valid pattern logged %q", captured.errors)
	}
}

func TestAscii(t *testing.T) {
	ctx := NewFieldContext()
	rule := Ascii()

	if err := rule.ValidationCallback(ctx.Rule(), []string{"Hello!"}); err != nil {
		t.Fatal("expected pass")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"héllo"}); err == nil {
		t.Fatal("expected fail")
	}
}

func TestSame(t *testing.T) {
	ctxWithData := NewFieldContextWithData(map[string][]string{"password_confirmation": {"secret"}})
	rule := Same("password_confirmation")

	if err := rule.ValidationCallback(ctxWithData.Rule(), []string{"secret"}); err != nil {
		t.Fatal("expected pass")
	}
	if err := rule.ValidationCallback(ctxWithData.Rule(), []string{"wrong"}); err == nil {
		t.Fatal("expected fail")
	}
}

func TestStartsEnds(t *testing.T) {
	ctx := NewFieldContext()

	if err := StartsWith("pre", "start").ValidationCallback(ctx.Rule(), []string{"prefix"}); err != nil {
		t.Fatal("startswith pass")
	}
	if err := DoesntStartWith("x").ValidationCallback(ctx.Rule(), []string{"abc"}); err != nil {
		t.Fatal("doesntstart pass")
	}
	if err := EndsWith(".com").ValidationCallback(ctx.Rule(), []string{"test.com"}); err != nil {
		t.Fatal("endswith pass")
	}
	if err := DoesntEndWith(".exe").ValidationCallback(ctx.Rule(), []string{"test.com"}); err != nil {
		t.Fatal("doesntend pass")
	}
}

func TestEmailIPJSON(t *testing.T) {
	ctx := NewFieldContext()

	if err := Email().ValidationCallback(ctx.Rule(), []string{"a@b.com"}); err != nil {
		t.Fatal("email pass")
	}
	if err := IPAddress().ValidationCallback(ctx.Rule(), []string{"192.168.1.1", "2001:db8::1"}); err != nil {
		t.Fatal("ip pass")
	}
	if err := JSON().ValidationCallback(ctx.Rule(), []string{`{"valid":true}`}); err != nil {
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
		if err := Email().ValidationCallback(ctx.Rule(), []string{value}); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
	// A browser's email input accepts a domain without a dot (an intranet host).
	for _, value := range []string{"bob@example.com", "first.last+tag@mail.example.co.uk", "bob@localhost"} {
		if err := Email().ValidationCallback(ctx.Rule(), []string{value}); err != nil {
			t.Errorf("refused %q: %v", value, err)
		}
	}
}

func TestIPAddressWithPort(t *testing.T) {
	ctx := NewFieldContext()
	rule := IPAddressWithPort()

	for _, value := range []string{"192.168.1.1:8080", "[2001:db8::1]:443"} {
		if err := rule.ValidationCallback(ctx.Rule(), []string{value}); err != nil {
			t.Errorf("expected %q to pass: %v", value, err)
		}
	}

	for _, value := range []string{"192.168.1.1", "2001:db8::1", "192.168.1.1:not-a-port", "2001:db8::1:443"} {
		if err := rule.ValidationCallback(ctx.Rule(), []string{value}); err == nil {
			t.Errorf("expected %q to fail", value)
		}
	}
}

func TestCasing(t *testing.T) {
	ctx := NewFieldContext()

	if err := Lowercase().ValidationCallback(ctx.Rule(), []string{"lower"}); err != nil {
		t.Fatal("lower pass")
	}
	if err := Uppercase().ValidationCallback(ctx.Rule(), []string{"UPPER"}); err != nil {
		t.Fatal("upper pass")
	}
}

func TestIn(t *testing.T) {
	ctx := NewFieldContext()
	rule := In([]string{"red", "blue"})

	if err := rule.ValidationCallback(ctx.Rule(), []string{"red"}); err != nil {
		t.Fatal("in pass")
	}
	if err := rule.ValidationCallback(ctx.Rule(), []string{"green"}); err == nil {
		t.Fatal("in fail")
	}
}

func TestEmptyValues(t *testing.T) {
	ctx := NewFieldContext()
	// Most rules skip empty values via 'if s == "" { continue }'
	if err := Email().ValidationCallback(ctx.Rule(), []string{""}); err != nil {
		t.Fatal("should skip empty email")
	}
	if err := IPAddress().ValidationCallback(ctx.Rule(), []string{""}); err != nil {
		t.Fatal("should skip empty IP")
	}
	if err := IPAddressWithPort().ValidationCallback(ctx.Rule(), []string{""}); err != nil {
		t.Fatal("should skip empty IP with port")
	}
}

func TestHexColor(t *testing.T) {
	ctx := NewFieldContext()
	for _, value := range []string{"red", "#fff", "#12345g", "#123456\n", "#1234567", " #123456"} {
		if err := HexColor().Validate(ctx.Rule(), []string{value}); err == nil {
			t.Errorf("HexColor() accepted %q", value)
		}
	}
	for _, value := range []string{"#1e90ff", "#1E90FF", ""} {
		if err := HexColor().Validate(ctx.Rule(), []string{value}); err != nil {
			t.Errorf("HexColor() refused %q: %v", value, err)
		}
	}
}

// URL accepts only an absolute URL with a host in the allowed schemes. A
// browser's url input, and so a crafted post, lets script URLs through, and a
// browser drops the spaces and controls around or inside one.
func TestURLAcceptsOnlyAbsoluteURLsInItsSchemes(t *testing.T) {
	ctx := NewFieldContext()
	for _, value := range []string{
		"javascript:alert(1)",
		"JaVaScRiPt:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		" javascript:alert(1)",
		"\x01javascript:alert(1)",
		"java\tscript:alert(1)",
		"https://example.com\n",
		" https://example.com",
		"/relative/path",
		"//evil.example",
		"example.com",
		"https://",
		"https://:80",
		"https:evil.example",
		"https:///path",
		"ftp://example.com",
	} {
		if err := URL().Validate(ctx.Rule(), []string{value}); err == nil {
			t.Errorf("URL() accepted %q", value)
		}
	}
	for _, value := range []string{"https://example.com", "HTTPS://Example.com/a?b=c#d", "http://localhost:8080/x", "https://user@example.com"} {
		if err := URL().Validate(ctx.Rule(), []string{value}); err != nil {
			t.Errorf("URL() refused %q: %v", value, err)
		}
	}
	if err := URL("FTP").Validate(ctx.Rule(), []string{"ftp://example.com"}); err != nil {
		t.Errorf(`URL("FTP") refused an ftp URL: %v`, err)
	}
	if err := URL("ftp").Validate(ctx.Rule(), []string{"https://example.com"}); err == nil {
		t.Error(`URL("ftp") accepted an https URL`)
	}
}
