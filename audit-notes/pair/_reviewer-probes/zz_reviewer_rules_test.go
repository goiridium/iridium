package rules

import (
	"strings"
	"testing"
	"time"
)

// Reviewer probe: Step with a small step and large, valid values.
func TestReviewerStepAcceptsLargeValidValues(t *testing.T) {
	ctx := NewFieldContext()
	for _, value := range []string{"0.07", "19.99", "1234.56", "1234567.89", "12345678.91", "987654321.01"} {
		err := Step(0.01).ValidationCallback(ctx, []string{value})
		t.Logf("Step(0.01) %q → %v", value, err)
		if err != nil {
			t.Errorf("Step(0.01) refused the valid value %q", value)
		}
	}
}

// Reviewer probe: array count rules and blank entries; Accepted with no value.
func TestReviewerArrayAndAcceptedEdges(t *testing.T) {
	ctx := NewFieldContext()
	blanks := make([]string, 1000)
	for i := range blanks {
		blanks[i] = " "
	}
	for name, tc := range map[string]struct {
		rule  *Rule
		value []string
	}{
		"ArrayMaxCount(5): 1000 blank entries": {ArrayMaxCount(5), blanks},
		"Accepted: empty value":                {Accepted(), []string{""}},
		"Accepted: no value":                   {Accepted(), nil},
	} {
		t.Run(name, func(t *testing.T) {
			err := tc.rule.ValidationCallback(ctx, tc.value)
			t.Logf("%d entries → %v", len(tc.value), err)
			if err == nil {
				t.Errorf("accepted")
			}
		})
	}
}

// Reviewer probe: a textarea's browser maxlength counts a line break as one
// character, but the form posts it as CRLF, and MaxLength counts runes of the
// posted value.
func TestReviewerMaxLengthCountsLineBreaksAsTheBrowserDoes(t *testing.T) {
	ctx := NewFieldContext()
	posted := "a\r\nb\r\nc\r\nd\r\ne" // the browser's value "a\nb\nc\nd\ne" is 9 characters
	err := MaxLength(9).ValidationCallback(ctx, []string{posted})
	t.Logf("MaxLength(9) %q → %v", posted, err)
	if err != nil {
		t.Errorf("a value the browser's maxlength=9 allowed was refused")
	}
}

// Reviewer probe: rule messages render their arguments cleanly.
func TestReviewerRuleMessagesFormatTheirArguments(t *testing.T) {
	ctx := NewFieldContext()
	after := time.Date(2026, 3, 1, 9, 30, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		rule  *Rule
		value string
	}{
		"Digits(3) with 12":    {Digits(3), "12"},
		"TimeAfter(2026-03-01)": {TimeAfter(after), "2026-02-01T00:00:00.000"},
	} {
		t.Run(name, func(t *testing.T) {
			err := tc.rule.ValidationCallback(ctx, []string{tc.value})
			t.Logf("%q → %v", tc.value, err)
			if err == nil {
				t.Fatalf("accepted %q", tc.value)
			}
			if strings.Contains(err.Error(), "%!") || strings.Contains(err.Error(), "+0000") {
				t.Errorf("message shows a formatting artefact: %q", err.Error())
			}
		})
	}
}

// Reviewer probes for section 3: inputs each rule should refuse.
func TestReviewerRulesRefuseEdgeInputs(t *testing.T) {
	ctx := NewFieldContext()
	for name, tc := range map[string]struct {
		rule  *Rule
		value string
	}{
		"Email: display-name form":       {Email(), "Bob <bob@example.com>"},
		"Email: quoted display name":     {Email(), `"Bob" <bob@example.com>`},
		"Email: dotless domain":          {Email(), "bob@localhost"},
		"MaxLength(5): 50 spaces":        {MaxLength(5), strings.Repeat(" ", 50)},
		"LengthBetween(0,5): 50 spaces":  {LengthBetween(0, 5), strings.Repeat(" ", 50)},
		"LengthBetween(0,5): 50 tabs":    {LengthBetween(0, 5), strings.Repeat("\t", 50)},
		"Decimals(2): 1e-10":             {Decimals(2), "1e-10"},
		"Decimals(2): 0x1p-10":           {Decimals(2), "0x1p-10"},
		"Numeric: hex float 0x1p4":       {Numeric(), "0x1p4"},
		"Digits(3): full-width 123":      {Digits(3), "１２３"},
		"Digits(3): Arabic-Indic 123":    {Digits(3), "١٢٣"},
		"Integer: full-width 12":         {Integer(), "１２"},
		"Regex(^[0-9]+$) newline suffix": {Regex(`^[0-9]+$`), "123\n"},
		"Regex([0-9]+) unanchored":       {Regex(`[0-9]+`), "abc1def"},
	} {
		t.Run(name, func(t *testing.T) {
			err := tc.rule.ValidationCallback(ctx, []string{tc.value})
			t.Logf("%q → %v", tc.value, err)
			if err == nil {
				t.Errorf("accepted %q", tc.value)
			}
		})
	}
}
