package static

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestFormSubmitIndicatorDoesNotReserveSpaceWhileIdle(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}

	rule := regexp.MustCompile(`\.ir-form-submit-indicator\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 {
		t.Fatal("expected form submit indicator styles in embedded stylesheet")
	}
	if strings.Contains(string(rule[1]), "display:inline-block") {
		t.Fatal("idle form submit indicator must not reserve button space")
	}
}

func TestFormCardWrapperLayoutIsInEmbeddedStylesheet(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}

	rule := regexp.MustCompile(`\[data-form-card-wrapper\](,[^{]+)*\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 3 || !strings.Contains(string(rule[2]), "grid-column:1/-1") {
		t.Fatal("form card wrapper layout must be defined by the stylesheet")
	}
}

func TestFormWidgetSurfaceIsInEmbeddedStylesheet(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}

	rule := regexp.MustCompile(`\[data-form-widget-surface\]\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 || !strings.Contains(string(rule[1]), "background-color:var(--color-card)") {
		t.Fatal("form widget surface styles must be defined by the stylesheet")
	}
}

func TestTopNavigationChevronsReflectFlyoutDirection(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}

	topRule := regexp.MustCompile(`\[data-sidebar\]\[data-side=top\] \[data-chevron-toggle\]:{1,2}after\{([^}]*)\}`).FindSubmatch(css)
	if len(topRule) != 2 || !strings.Contains(string(topRule[1]), "rotate:0deg") {
		t.Fatal("top-level navigation chevrons must point down")
	}

	flyoutRule := regexp.MustCompile(`\[data-flyout\]\[data-side=top\] \[data-chevron-toggle\]:{1,2}after\{([^}]*)\}`).FindSubmatch(css)
	if len(flyoutRule) != 2 || !strings.Contains(string(flyoutRule[1]), "rotate:-90deg") {
		t.Fatal("top navigation flyout chevrons must point right")
	}
}

func TestTableTopBarCentresFilterControls(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}

	rule := regexp.MustCompile(`@container ir-table \(min-width:640px\)\{\.ir-table-topbar\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 || !strings.Contains(string(rule[1]), "align-items:center") {
		t.Fatal("desktop table topbar controls must be vertically centred")
	}
}

func TestPaginatedTableLoadingOverlayIsPositionedOutsideTheFlow(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}

	rule := regexp.MustCompile(`\.ir-table-loading-overlay\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 {
		t.Fatal("expected paginated table loading overlay styles in embedded stylesheet")
	}
	styles := string(rule[1])
	if !strings.Contains(styles, "position:absolute") || !strings.Contains(styles, "inset:0") {
		t.Fatal("paginated table loading overlay must not participate in table flow")
	}
}

func TestConfirmationMessagePreservesLineBreaks(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}

	rule := regexp.MustCompile(`\.whitespace-pre-line\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 || !strings.Contains(string(rule[1]), "white-space:pre-line") {
		t.Fatal("confirmation messages must preserve newline characters")
	}
}

func TestHeaderWidgetsAreSpacedFromPageContent(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}

	rule := regexp.MustCompile(`(?:^|\})\.ir-panel-page-widgets\[data-has-widgets\]\+\.ir-panel-page-content\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 || !strings.Contains(string(rule[1]), "margin-top:calc(var(--spacing) * 4)") {
		t.Fatal("page content must keep the widget gap below header widgets")
	}
}

// Grid layouts and column spans take a 2xl breakpoint (fieldUtil writes
// 2xl:grid-cols-N and 2xl:col-span-N), but the stylesheet had no 2xl rules,
// so SchemaColumns({"xs": 1, "2xl": 4}) rendered a class that did nothing.
// Every breakpoint the builders write has its rules.
func TestEveryGridBreakpointHasRules(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}
	for _, breakpoint := range []string{"sm", "md", "lg", "xl", "2xl"} {
		for n := 1; n <= 12; n++ {
			for _, utility := range []string{"grid-cols", "col-span"} {
				class := fmt.Sprintf("%s:%s-%d", breakpoint, utility, n)
				if !strings.Contains(string(css), classSelector(class)+"{") {
					t.Errorf("no rule for %s", class)
				}
			}
		}
	}
}

// classSelector is the selector Tailwind writes for a class: ':' escaped, and
// a leading digit as its code point ("2xl:" becomes `\32 xl\:`).
func classSelector(class string) string {
	var b strings.Builder
	b.WriteByte('.')
	for i, r := range class {
		switch {
		case i == 0 && r >= '0' && r <= '9':
			fmt.Fprintf(&b, `\%x `, r)
		case r == ':':
			b.WriteString(`\:`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
