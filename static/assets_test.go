package static

import (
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
