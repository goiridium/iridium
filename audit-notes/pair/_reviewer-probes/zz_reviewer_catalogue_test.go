package translations_test

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/i18n/translations"
)

var reviewerVerb = regexp.MustCompile(`%(?:\[\d+\])?[-+# 0]*\d*(?:\.\d+)?[a-zA-Z%]|\{\d+\}|\{[a-zA-Z_]+\}`)

func reviewerPlaceholders(s string) []string {
	found := reviewerVerb.FindAllString(s, -1)
	out := make([]string, 0, len(found))
	for _, f := range found {
		if f != "%%" {
			out = append(out, f)
		}
	}
	return out
}

func reviewerSorted(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

// Reviewer probe: key parity, placeholder parity (order-sensitive and as a set),
// untranslated values and markup, per locale against En.
func TestReviewerCatalogueParity(t *testing.T) {
	locales := map[string]map[string]string{
		"ar": translations.Ar, "de": translations.De, "es": translations.Es, "fr": translations.Fr,
		"ja": translations.Ja, "ko": translations.Ko, "pt": translations.Pt, "zh": translations.Zh,
	}
	en := translations.En
	names := make([]string, 0, len(locales))
	for name := range locales {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		catalogue := locales[name]
		var missing, extra, placeholderSet, placeholderOrder, same []string
		for key, enValue := range en {
			value, ok := catalogue[key]
			if !ok {
				missing = append(missing, key)
				continue
			}
			want, got := reviewerPlaceholders(enValue), reviewerPlaceholders(value)
			if fmt.Sprint(reviewerSorted(want)) != fmt.Sprint(reviewerSorted(got)) {
				placeholderSet = append(placeholderSet, fmt.Sprintf("%s en%v %s%v", key, want, name, got))
			} else if fmt.Sprint(want) != fmt.Sprint(got) {
				placeholderOrder = append(placeholderOrder, fmt.Sprintf("%s en%v %s%v", key, want, name, got))
			}
			if value == enValue && len(strings.Fields(enValue)) > 1 {
				same = append(same, key)
			}
		}
		for key := range catalogue {
			if _, ok := en[key]; !ok {
				extra = append(extra, key)
			}
		}
		sort.Strings(missing)
		sort.Strings(extra)
		sort.Strings(placeholderSet)
		sort.Strings(placeholderOrder)
		sort.Strings(same)
		t.Logf("%s: %d keys (en %d); missing %d %v; extra %d %v", name, len(catalogue), len(en), len(missing), missing, len(extra), extra)
		for _, line := range placeholderSet {
			t.Logf("%s PLACEHOLDER SET: %s", name, line)
		}
		for _, line := range placeholderOrder {
			t.Logf("%s placeholder order: %s", name, line)
		}
		if len(same) > 0 {
			t.Logf("%s identical to English (multi-word): %d %v", name, len(same), same)
		}
	}
	// Markup and mixed placeholder styles in English.
	keys := make([]string, 0, len(en))
	for key := range en {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := en[key]
		if strings.ContainsAny(value, "<>&") {
			t.Logf("en markup: %s = %q", key, value)
		}
		p := reviewerPlaceholders(value)
		hasPrintf, hasBrace := false, false
		for _, v := range p {
			if strings.HasPrefix(v, "{") {
				hasBrace = true
			} else {
				hasPrintf = true
			}
		}
		if hasBrace {
			t.Logf("en brace placeholders: %s = %q (printf too: %v)", key, value, hasPrintf)
		}
	}
	for _, name := range names {
		for key, value := range locales[name] {
			if strings.ContainsAny(value, "<>") {
				t.Logf("%s markup: %s = %q", name, key, value)
			}
		}
	}
}
