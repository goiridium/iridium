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

	rule := regexp.MustCompile(`\[data-form-card-wrapper\]\{([^}]*)\}`).FindSubmatch(css)
	if len(rule) != 2 || !strings.Contains(string(rule[1]), "grid-column:1/-1") {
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
