package rules_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/rules"
)

func TestActiveURL(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.ActiveURL[TestStruct]()

	if ok, _ := cb(ctx, []string{"https://example.com"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(ctx, []string{"not-a-url"}); ok {
		t.Fatal("expected fail")
	}
}

func TestAlphaFamily(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := rules.Alpha[TestStruct]()(ctx, []string{"abc"}); !ok {
		t.Fatal("alpha pass")
	}
	if ok, _ := rules.AlphaDash[TestStruct]()(ctx, []string{"a-b_c"}); !ok {
		t.Fatal("alpha-dash pass")
	}
	if ok, _ := rules.AlphaNumeric[TestStruct]()(ctx, []string{"ab12"}); !ok {
		t.Fatal("alnum pass")
	}
}

func TestAscii(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Ascii[TestStruct]()

	if ok, _ := cb(ctx, []string{"Hello!"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(ctx, []string{"héllo"}); ok {
		t.Fatal("expected fail")
	}
}

func TestConfirmed(t *testing.T) {
	ctxWithConfirmation := NewFieldContextWithData(map[string][]string{"password_confirmation": {"secret"}})
	cb := rules.Confirmed[TestStruct]("password_confirmation")

	if ok, _ := cb(ctxWithConfirmation, []string{"secret"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(ctxWithConfirmation, []string{"Secret"}); ok {
		t.Fatal("expected fail")
	}
}

func TestDifferentField(t *testing.T) {
	ctxWithUsername := NewFieldContextWithData(map[string][]string{"username": {"alice"}})
	cb := rules.DifferentField[TestStruct]("username")

	if ok, _ := cb(ctxWithUsername, []string{"bob"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := cb(ctxWithUsername, []string{"alice"}); ok {
		t.Fatal("expected fail")
	}
}

func TestDoesntStartEndWith(t *testing.T) {
	ctx := NewFieldContext()

	ds := rules.DoesntStartWith[TestStruct]("x", "y")
	if ok, _ := ds(ctx, []string{"abc"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := ds(ctx, []string{"xray"}); ok {
		t.Fatal("expected fail")
	}

	de := rules.DoesntEndWith[TestStruct]("x", "y")
	if ok, _ := de(ctx, []string{"abz"}); !ok {
		t.Fatal("expected pass")
	}
	if ok, _ := de(ctx, []string{"pony"}); ok {
		t.Fatal("expected fail")
	}
}

func TestEmailEndsStartsRegex(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := rules.Email[TestStruct]()(ctx, []string{"a@b.com"}); !ok {
		t.Fatal("email pass")
	}
	if ok, _ := rules.EndsWith[TestStruct](".com", ".org")(ctx, []string{"site.com"}); !ok {
		t.Fatal("endswith pass")
	}
	if ok, _ := rules.StartsWithRule[TestStruct]("pre", "start")(ctx, []string{"prefix"}); !ok {
		t.Fatal("startswith pass")
	}
	if ok, _ := rules.NotRegexRule[TestStruct](`\s`, "no spaces")(ctx, []string{"no_space"}); !ok {
		t.Fatal("not-regex pass")
	}
}

func TestHexColorIPJSONCaseURLIDs(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := rules.HexColor[TestStruct]()(ctx, []string{"#fff", "#A1B2C3"}); !ok {
		t.Fatal("hex color pass")
	}
	if ok, _ := rules.IPAddress[TestStruct]()(ctx, []string{"192.168.0.1", "2001:db8::1"}); !ok {
		t.Fatal("ip pass")
	}
	if ok, _ := rules.Json[TestStruct]()(ctx, []string{`{"a":1}`}); !ok {
		t.Fatal("json pass")
	}
	if ok, _ := rules.Lowercase[TestStruct]()(ctx, []string{"lower"}); !ok {
		t.Fatal("lower pass")
	}
	if ok, _ := rules.Uppercase[TestStruct]()(ctx, []string{"UP"}); !ok {
		t.Fatal("upper pass")
	}
	if ok, _ := rules.URL[TestStruct]()(ctx, []string{"https://ex.com"}); !ok {
		t.Fatal("url pass")
	}
	if ok, _ := rules.ULID[TestStruct]()(ctx, []string{"01H455VB4EXAMPLEEXAMPLEEX"}); !ok {
		t.Fatal("ulid pass")
	}
	if ok, _ := rules.UUID[TestStruct]()(ctx, []string{"550e8400-e29b-41d4-a716-446655440000"}); !ok {
		t.Fatal("uuid pass")
	}
}

func TestInNotInEnumSizeLength(t *testing.T) {
	ctx := NewFieldContext()

	if ok, _ := rules.In[TestStruct]([]string{"a", "b"})(ctx, []string{"a"}); !ok {
		t.Fatal("in pass")
	}
}

func TestAlpha(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Alpha[TestStruct]()

	// Should pass - only letters
	if ok, _ := cb(ctx, []string{"abc", "XYZ"}); !ok {
		t.Fatal("expected pass with letters only")
	}

	// Should fail - contains numbers
	if ok, _ := cb(ctx, []string{"abc123"}); ok {
		t.Fatal("expected fail with numbers")
	}

	// Should fail - contains special chars
	if ok, _ := cb(ctx, []string{"abc-def"}); ok {
		t.Fatal("expected fail with special chars")
	}
}

func TestAlphaNumeric(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.AlphaNumeric[TestStruct]()

	// Should pass
	if ok, _ := cb(ctx, []string{"abc123"}); !ok {
		t.Fatal("expected pass with letters and numbers")
	}

	// Should fail - contains special chars
	if ok, _ := cb(ctx, []string{"abc-123"}); ok {
		t.Fatal("expected fail with special chars")
	}
}

func TestEmail(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Email[TestStruct]()

	// Should pass - valid emails
	if ok, _ := cb(ctx, []string{"user@example.com"}); !ok {
		t.Fatal("expected pass with valid email")
	}

	if ok, _ := cb(ctx, []string{"test.user+tag@example.co.uk"}); !ok {
		t.Fatal("expected pass with complex email")
	}

	// Should fail - invalid emails
	if ok, _ := cb(ctx, []string{"notanemail"}); ok {
		t.Fatal("expected fail without @")
	}

	if ok, _ := cb(ctx, []string{"@example.com"}); ok {
		t.Fatal("expected fail without user")
	}
}

func TestIn(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.In[TestStruct]([]string{"red", "green", "blue"})

	// Should pass
	if ok, _ := cb(ctx, []string{"red"}); !ok {
		t.Fatal("expected pass with allowed value")
	}

	if ok, _ := cb(ctx, []string{"red", "blue"}); !ok {
		t.Fatal("expected pass with multiple allowed values")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"yellow"}); ok {
		t.Fatal("expected fail with disallowed value")
	}
}

func TestNotIn(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.NotIn[TestStruct]([]string{"admin", "root", "system"})

	// Should pass
	if ok, _ := cb(ctx, []string{"user"}); !ok {
		t.Fatal("expected pass with allowed value")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"admin"}); ok {
		t.Fatal("expected fail with forbidden value")
	}
}

func TestMatches(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Matches[TestStruct](`^[A-Z]{3}$`, "Must be 3 uppercase letters")

	// Should pass
	if ok, _ := cb(ctx, []string{"ABC"}); !ok {
		t.Fatal("expected pass with matching pattern")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"AB"}); ok {
		t.Fatal("expected fail with non-matching pattern")
	}
}

func TestURL(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.URL[TestStruct]()

	// Should pass
	if ok, _ := cb(ctx, []string{"https://example.com"}); !ok {
		t.Fatal("expected pass with valid URL")
	}

	if ok, _ := cb(ctx, []string{"http://sub.example.com/path"}); !ok {
		t.Fatal("expected pass with URL and path")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"example.com"}); ok {
		t.Fatal("expected fail without scheme")
	}

	if ok, _ := cb(ctx, []string{"ftp://example.com"}); ok {
		t.Fatal("expected fail with non-http scheme")
	}
}

func TestUUID(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.UUID[TestStruct]()

	// Should pass - valid UUIDs
	if ok, _ := cb(ctx, []string{"550e8400-e29b-41d4-a716-446655440000"}); !ok {
		t.Fatal("expected pass with valid UUID v4")
	}

	// Should fail - invalid UUIDs
	if ok, _ := cb(ctx, []string{"not-a-uuid"}); ok {
		t.Fatal("expected fail with invalid format")
	}

	if ok, _ := cb(ctx, []string{"550e8400-e29b-41d4-a716"}); ok {
		t.Fatal("expected fail with incomplete UUID")
	}
}

func TestAlphaDash(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.AlphaDash[TestStruct]()

	// Should pass
	if ok, _ := cb(ctx, []string{"user-name_123"}); !ok {
		t.Fatal("expected pass with letters, dashes, underscores")
	}

	// Should fail - contains other chars
	if ok, _ := cb(ctx, []string{"user name"}); ok {
		t.Fatal("expected fail with space")
	}
}

func TestSameField(t *testing.T) {
	ctxWithField := NewFieldContextWithData(map[string][]string{"reference": {"match"}})
	cb := rules.SameField[TestStruct]("reference")

	// Should pass
	if ok, _ := cb(ctxWithField, []string{"match"}); !ok {
		t.Fatal("expected pass with matching value")
	}

	// Should fail
	if ok, _ := cb(ctxWithField, []string{"different"}); ok {
		t.Fatal("expected fail with different value")
	}
}

func TestStartsWithRule(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.StartsWithRule[TestStruct]("http://", "https://")

	// Should pass
	if ok, _ := cb(ctx, []string{"https://example.com"}); !ok {
		t.Fatal("expected pass with allowed prefix")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"ftp://example.com"}); ok {
		t.Fatal("expected fail with disallowed prefix")
	}
}

func TestEndsWith(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.EndsWith[TestStruct](".jpg", ".png", ".gif")

	// Should pass
	if ok, _ := cb(ctx, []string{"image.png"}); !ok {
		t.Fatal("expected pass with allowed suffix")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"image.bmp"}); ok {
		t.Fatal("expected fail with disallowed suffix")
	}
}

func TestHexColor(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.HexColor[TestStruct]()

	// Should pass
	if ok, _ := cb(ctx, []string{"#fff"}); !ok {
		t.Fatal("expected pass with 3-digit hex")
	}

	if ok, _ := cb(ctx, []string{"#A1B2C3"}); !ok {
		t.Fatal("expected pass with 6-digit hex")
	}

	if ok, _ := cb(ctx, []string{"#A1B2C3FF"}); !ok {
		t.Fatal("expected pass with 8-digit hex")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"#GGG"}); ok {
		t.Fatal("expected fail with invalid hex chars")
	}

	if ok, _ := cb(ctx, []string{"fff"}); ok {
		t.Fatal("expected fail without #")
	}
}

func TestIPAddress(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.IPAddress[TestStruct]()

	// Should pass - IPv4
	if ok, _ := cb(ctx, []string{"192.168.0.1"}); !ok {
		t.Fatal("expected pass with valid IPv4")
	}

	// Should pass - IPv6
	if ok, _ := cb(ctx, []string{"2001:db8::1"}); !ok {
		t.Fatal("expected pass with valid IPv6")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"999.999.999.999"}); ok {
		t.Fatal("expected fail with invalid IPv4")
	}
}

func TestJson(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Json[TestStruct]()

	// Should pass
	if ok, _ := cb(ctx, []string{`{"key":"value"}`}); !ok {
		t.Fatal("expected pass with valid JSON object")
	}

	if ok, _ := cb(ctx, []string{`[1,2,3]`}); !ok {
		t.Fatal("expected pass with valid JSON array")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{`{invalid}`}); ok {
		t.Fatal("expected fail with invalid JSON")
	}
}

func TestLowercase(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Lowercase[TestStruct]()

	// Should pass
	if ok, _ := cb(ctx, []string{"lowercase"}); !ok {
		t.Fatal("expected pass with lowercase string")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"Lowercase"}); ok {
		t.Fatal("expected fail with uppercase letter")
	}
}

func TestUppercase(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.Uppercase[TestStruct]()

	// Should pass
	if ok, _ := cb(ctx, []string{"UPPERCASE"}); !ok {
		t.Fatal("expected pass with uppercase string")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"Uppercase"}); ok {
		t.Fatal("expected fail with lowercase letter")
	}
}

func TestMACAddress(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.MACAddress[TestStruct]()

	// Should pass
	if ok, _ := cb(ctx, []string{"00:1A:2B:3C:4D:5E"}); !ok {
		t.Fatal("expected pass with colon-separated MAC")
	}

	if ok, _ := cb(ctx, []string{"00-1A-2B-3C-4D-5E"}); !ok {
		t.Fatal("expected pass with dash-separated MAC")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"00:1A:2B:3C:4D"}); ok {
		t.Fatal("expected fail with incomplete MAC")
	}
}

func TestULID(t *testing.T) {
	ctx := NewFieldContext()
	cb := rules.ULID[TestStruct]()

	// Should pass
	if ok, _ := cb(ctx, []string{"01H455VB4EXAMPLEEXAMPLEEX"}); !ok {
		t.Fatal("expected pass with valid ULID")
	}

	// Should fail
	if ok, _ := cb(ctx, []string{"not-a-ulid"}); ok {
		t.Fatal("expected fail with invalid format")
	}
}
