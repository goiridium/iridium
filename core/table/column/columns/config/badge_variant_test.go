package config

import (
	"os"
	"regexp"
	"testing"
)

// A badge variant without a rule in the stylesheet renders unstyled, so every
// variant, the status ones included, needs one.
func TestEveryBadgeVariantIsStyled(t *testing.T) {
	css, err := os.ReadFile("../../../../../static/iridium.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range []BadgeVariant{
		BadgeDefault, BadgePrimary, BadgeSecondary, BadgeDestructive, BadgeOutline,
		BadgeSuccess, BadgeWarning, BadgeInfo,
	} {
		rule := regexp.MustCompile(`\.` + regexp.QuoteMeta(string(variant)) + `\s*\{`)
		if !rule.Match(css) {
			t.Errorf("static/iridium.css has no rule of its own for %s", variant)
		}
	}
}
