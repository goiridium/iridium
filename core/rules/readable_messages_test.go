package rules

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxkeys"
)

// localeFieldContext is a field context whose request asks for locale.
func localeFieldContext(locale string) *ctxform.Field[TestStruct] {
	ctx := NewFieldContext()
	request := httptest.NewRequest("POST", "/", nil)
	ctx.Request = request.WithContext(context.WithValue(request.Context(), ctxkeys.Locale, locale))
	return ctx
}

// Size limits were written in bytes in every locale ("5242880 bytes"). They
// read as a size the user knows now, in each locale's words and decimal
// separator, and no locale is left with a verb that prints "%!".
func TestSizeLimitsAreReadable(t *testing.T) {
	for locale, want := range map[string][3]string{
		"en": {"5 MB", "1.5 MB", "500 bytes"},
		"fr": {"5 Mo", "1,5 Mo", "500 octets"},
		"de": {"5 MB", "1,5 MB", "500 Bytes"},
		"es": {"5 MB", "1,5 MB", "500 bytes"},
		"pt": {"5 MB", "1,5 MB", "500 bytes"},
		"ja": {"5 MB", "1.5 MB", "500バイト"},
		"ko": {"5 MB", "1.5 MB", "500바이트"},
		"zh": {"5 MB", "1.5 MB", "500 字节"},
		"ar": {"5 MB", "1.5 MB", "500 بايت"},
	} {
		ctx := localeFieldContext(locale)
		for index, limit := range []int64{5 << 20, 1536 << 10, 500} {
			big := []FileRuleData{testFile{size: limit + 1}}
			for _, err := range []error{
				MaxFileSize(limit).ValidationCallback(ctx, big),
				MaxDirSizeBytes(limit).ValidationCallback(ctx, big),
			} {
				if err == nil || !strings.Contains(err.Error(), want[index]) || strings.Contains(err.Error(), "%!") {
					t.Errorf("%s, limit %d: %v; want it to name %q", locale, limit, err, want[index])
				}
			}
		}
	}
}

// A limit of one byte read "1 bytes".
func TestASizeOfOneByteIsSingular(t *testing.T) {
	for locale, want := range map[string]string{"en": "(1 byte)", "fr": "(1 octet)", "de": "(1 Byte)", "ja": "1バイト"} {
		err := MaxFileSize(1).ValidationCallback(localeFieldContext(locale), []FileRuleData{testFile{size: 2}})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v; want it to name %q", locale, err, want)
		}
	}
}

// Same and Prohibits named the other field by its form path ("Password",
// "Items[0].Secret"). They name it by its label when the rule's context can
// tell it, and by the path's last part in words otherwise.
func TestSameAndProhibitsNameTheOtherFieldByItsLabel(t *testing.T) {
	ctx := NewFieldContextWithData(map[string][]string{"Password": {"secret"}})
	ctx.LabelFn = func(path string) (string, bool) {
		if path == "Password" {
			return "Mot de passe", true
		}
		return "", false
	}
	for name, err := range map[string]error{
		"Same":      Same("Password").ValidationCallback(ctx, []string{"other"}),
		"Prohibits": Prohibits("Password").ValidationCallback(ctx, []string{"set"}),
	} {
		if err == nil || !strings.Contains(err.Error(), "Mot de passe") {
			t.Errorf("%s: %v; want the other field's label", name, err)
		}
	}
	unlabelled := NewFieldContextWithData(map[string][]string{"Items[0].SecretCode": {"secret"}})
	if err := Same("Items[0].SecretCode").ValidationCallback(unlabelled, []string{"other"}); err == nil || !strings.Contains(err.Error(), "Secret code") || strings.Contains(err.Error(), "Items") {
		t.Errorf("without labels: %v; want the name in words", err)
	}
}
