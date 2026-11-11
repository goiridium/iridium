package fields_test

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/field/components"
	fields "github.com/goiridium/iridium/view/blocks/fields"
)

func TestTextInputOnlyRendersExplicitInputMode(t *testing.T) {
	input := components.NewInputConcrete("Name")

	var html bytes.Buffer
	if err := fields.NewInput(input).Component().Render(context.Background(), &html); err != nil {
		t.Fatalf("render default input: %v", err)
	}
	if strings.Contains(html.String(), "inputmode=") {
		t.Fatalf("expected default input mode to be omitted, got %s", html.String())
	}

	input.ModeStr = "none"
	html.Reset()
	if err := fields.NewInput(input).Component().Render(context.Background(), &html); err != nil {
		t.Fatalf("render explicit input mode: %v", err)
	}
	if !strings.Contains(html.String(), `inputmode="none"`) {
		t.Fatalf("expected explicit input mode to render, got %s", html.String())
	}
}

func TestTextInputRendersInitialValueAsHTMLValue(t *testing.T) {
	input := components.NewInputConcrete("VirtualChannel").Integer()
	input.SetValue([]string{"213"})

	var html bytes.Buffer
	if err := fields.NewInput(input).Component().Render(context.Background(), &html); err != nil {
		t.Fatalf("render numeric input: %v", err)
	}

	markup := html.String()
	if !strings.Contains(markup, `value="213"`) {
		t.Fatalf("expected initial value attribute, got %s", markup)
	}
	if strings.Contains(markup, `:value=`) {
		t.Fatalf("expected initial value not to be Alpine-bound, got %s", markup)
	}
	if strings.Contains(markup, ` min=`) || strings.Contains(markup, ` max=`) {
		t.Fatalf("expected unset numeric bounds to be omitted, got %s", markup)
	}
}

func TestTextInputRendersExplicitNumericBounds(t *testing.T) {
	input := components.NewInputConcrete("VirtualChannel").
		Integer().
		MinValue(-1).
		MaxValue(512)

	var html bytes.Buffer
	if err := fields.NewInput(input).Component().Render(context.Background(), &html); err != nil {
		t.Fatalf("render bounded numeric input: %v", err)
	}

	markup := html.String()
	if !strings.Contains(markup, `min="-1"`) || !strings.Contains(markup, `max="512"`) {
		t.Fatalf("expected explicit numeric bounds, got %s", markup)
	}
}

// The server never keeps or renders a password, so form state must leave its
// value to the browser; the input says so, and only a password does.
func TestOnlyAPasswordInputLeavesItsValueToTheBrowser(t *testing.T) {
	for name, tc := range map[string]struct {
		input *components.InputConcrete
		want  bool
	}{
		"password":        {components.NewInputConcrete("Secret").Password(), true},
		"visual password": {components.NewInputConcrete("Code").VisualPassword(), false},
		"text":            {components.NewInputConcrete("Name"), false},
	} {
		t.Run(name, func(t *testing.T) {
			var html bytes.Buffer
			if err := fields.NewInput(tc.input).Component().Render(context.Background(), &html); err != nil {
				t.Fatalf("render: %v", err)
			}
			if got := strings.Contains(html.String(), "data-iridium-unretained"); got != tc.want {
				t.Fatalf("data-iridium-unretained rendered %v, want %v: %s", got, tc.want, html.String())
			}
		})
	}
}

// The input had a class of its own and spread the app's attributes after it,
// so Attributes({"class": ...}) rendered a second class attribute that the
// browser ignored. The app's class joins the input's.
func TestAnAppsClassJoinsTheInputsOwn(t *testing.T) {
	input := components.NewInputConcrete("Name")
	input.AttributesMap = templ.Attributes{"class": "app-field", "data-app": "kept"}

	var out bytes.Buffer
	if err := fields.NewInput(input).Component().Render(context.Background(), &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	tag := regexp.MustCompile(`<input[^>]*name="Name"[^>]*>`).FindString(out.String())
	classes := regexp.MustCompile(`\sclass="([^"]*)"`).FindAllStringSubmatch(tag, -1)
	if len(classes) != 1 || !strings.Contains(classes[0][1], "ir-input") || !strings.Contains(classes[0][1], "app-field") {
		t.Fatalf("the input's class attributes are %q, want one holding ir-input and app-field: %s", classes, tag)
	}
}
