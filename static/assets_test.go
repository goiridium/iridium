package static

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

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

// A form widget's surface is a bordered card around its form, and had no
// room inside it: the fields and the submit button touched its edges.
func TestAFormWidgetsSurfaceHasRoomAroundItsForm(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}
	rule := regexp.MustCompile(`\[data-form-widget-surface\]\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 {
		t.Fatal("no rule for the form widget's surface")
	}
	for _, room := range []string{"padding-inline:calc(var(--spacing) * 6)", "padding-block:calc(var(--spacing) * 6)"} {
		if !strings.Contains(string(rule[1]), room) {
			t.Errorf("the surface's rule %s has no %s", rule[1], room)
		}
	}
}

// The widget grid stretches its cells to the row, but a chart's card kept
// the height of its content: in a row of charts, one without a description
// ended above the others.
func TestACardFillsItsCellOfTheWidgetGrid(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}
	if !regexp.MustCompile(`\.ir-panel-page-widgets-grid>\*>\[data-widget\]>\.ir-card\{height:100%\}`).Match(css) {
		t.Fatal("a card in the widget grid must fill its cell")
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

// The top bar's controls share one row: inputs line up on their bottom edge,
// under any labels above them, and the live status toggle, shorter than the
// buttons beside it, centres itself on the row.
func TestTableTopBarAlignsItsControls(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}

	rule := regexp.MustCompile(`\.ir-table-topbar\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 || !strings.Contains(string(rule[1]), "align-items:flex-end") {
		t.Fatal("table topbar controls must line up on their bottom edge")
	}
	live := regexp.MustCompile(`\.ir-table-live-update-tooltip\{([^}]*)\}`).FindSubmatch(css)
	if len(live) != 2 || !strings.Contains(string(live[1]), "align-self:center") {
		t.Fatal("the table's live status toggle must be vertically centred on the topbar row")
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

// Grid layouts and column spans take a 2xl breakpoint (fieldutil writes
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

// An image column kept its 2rem size whatever class it was given (the rule
// was outside the components layer, so it beat utilities), and preflight's
// max-width: 100% could squash it in a narrow column. The rule crops the
// image, keeps its size and is in the components layer.
func TestImageColumnSizeCanBeOverridden(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}
	rule := regexp.MustCompile(`\.ir-image-column\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 {
		t.Fatal("no .ir-image-column rule in the embedded stylesheet")
	}
	for _, want := range []string{"object-fit:" + "cover", "max-width:" + "none", "flex-" + "shrink:0"} {
		if !strings.Contains(string(rule[1]), want) {
			t.Errorf(".ir-image-column has no %s: %s", want, rule[1])
		}
	}
	if blocks := enclosingBlocks(string(css), strings.Index(string(css), ".ir-image-column{")); len(blocks) == 0 || blocks[0] != "@layer components" {
		t.Errorf(".ir-image-column is in %q, not the components layer", blocks)
	}
}

// enclosingBlocks returns the selectors or at-rules of the blocks open at
// position at in css, outermost first.
func enclosingBlocks(css string, at int) []string {
	var open []string
	start := 0
	for i := 0; i < at; i++ {
		switch css[i] {
		case '{':
			open = append(open, strings.TrimSpace(css[start:i]))
			start = i + 1
		case '}':
			if len(open) > 0 {
				open = open[:len(open)-1]
			}
			start = i + 1
		case ';':
			start = i + 1
		}
	}
	return open
}

// A disabled select said aria-disabled="true", but its trigger is a div and
// the stylesheet styled only :disabled, so it looked enabled (on a view page,
// say). The trigger is dimmed and inert when aria-disabled.
func TestADisabledSelectLooksDisabled(t *testing.T) {
	css, err := FS.ReadFile("assets/css/iridium.css")
	if err != nil {
		t.Fatalf("read embedded stylesheet: %v", err)
	}
	rule := regexp.MustCompile(`\.ir-select-trigger\[aria-disabled=true\]\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 || !strings.Contains(string(rule[1]), "opacity:.5") || !strings.Contains(string(rule[1]), "pointer-events:none") {
		t.Fatalf("no disabled style for the select trigger: %q", rule)
	}
}
