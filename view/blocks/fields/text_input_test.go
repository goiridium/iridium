package fields_test

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/field/fields"
	blockfields "github.com/goiridium/iridium/view/blocks/fields"
)

func TestTextInputOnlyRendersExplicitInputMode(t *testing.T) {
	input := fields.NewInputConcrete("Name")

	var html bytes.Buffer
	if err := blockfields.NewInput(input).Component().Render(context.Background(), &html); err != nil {
		t.Fatalf("render default input: %v", err)
	}
	if strings.Contains(html.String(), "inputmode=") {
		t.Fatalf("expected default input mode to be omitted, got %s", html.String())
	}

	input.ModeStr = "none"
	html.Reset()
	if err := blockfields.NewInput(input).Component().Render(context.Background(), &html); err != nil {
		t.Fatalf("render explicit input mode: %v", err)
	}
	if !strings.Contains(html.String(), `inputmode="none"`) {
		t.Fatalf("expected explicit input mode to render, got %s", html.String())
	}
}

func TestTextInputRendersInitialValueAsHTMLValue(t *testing.T) {
	input := fields.NewInputConcrete("VirtualChannel").Integer()
	input.SetValue([]string{"213"})

	var html bytes.Buffer
	if err := blockfields.NewInput(input).Component().Render(context.Background(), &html); err != nil {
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
	input := fields.NewInputConcrete("VirtualChannel").
		Integer().
		MinValue(-1).
		MaxValue(512)

	var html bytes.Buffer
	if err := blockfields.NewInput(input).Component().Render(context.Background(), &html); err != nil {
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
		input *fields.InputConcrete
		want  bool
	}{
		"password":        {fields.NewInputConcrete("Secret").Password(), true},
		"visual password": {fields.NewInputConcrete("Code").VisualPassword(), false},
		"text":            {fields.NewInputConcrete("Name"), false},
	} {
		t.Run(name, func(t *testing.T) {
			var html bytes.Buffer
			if err := blockfields.NewInput(tc.input).Component().Render(context.Background(), &html); err != nil {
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
	input := fields.NewInputConcrete("Name")
	input.AttributesMap = templ.Attributes{"class": "app-field", "data-app": "kept"}

	var out bytes.Buffer
	if err := blockfields.NewInput(input).Component().Render(context.Background(), &out); err != nil {
		t.Fatalf("render: %v", err)
	}
	tag := regexp.MustCompile(`<input[^>]*name="Name"[^>]*>`).FindString(out.String())
	classes := regexp.MustCompile(`\sclass="([^"]*)"`).FindAllStringSubmatch(tag, -1)
	if len(classes) != 1 || !strings.Contains(classes[0][1], "ir-input") || !strings.Contains(classes[0][1], "app-field") {
		t.Fatalf("the input's class attributes are %q, want one holding ir-input and app-field: %s", classes, tag)
	}
}

// The input wrote autocomplete="on" or "off" ahead of the app's attributes,
// and the browser keeps the first: a sign-up form's new-password or a code's
// one-time-code was ignored. The app's own autocomplete is the only one.
func TestAnAppsAutocompleteIsTheInputsOwn(t *testing.T) {
	for _, token := range []string{"off", "on", "current-password"} {
		input := fields.NewInputConcrete("Password").Password().Autocomplete(token)
		input.AttributesMap = templ.Attributes{"autocomplete": "new-password"}

		var out bytes.Buffer
		if err := blockfields.NewInput(input).Component().Render(context.Background(), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		tag := regexp.MustCompile(`<input[^>]*name="Password"[^>]*>`).FindString(out.String())
		values := regexp.MustCompile(`\sautocomplete="([^"]*)"`).FindAllStringSubmatch(tag, -1)
		if len(values) != 1 || values[0][1] != "new-password" {
			t.Fatalf("with Autocomplete(%q), the input's autocomplete attributes are %q, want only new-password: %s", token, values, tag)
		}
	}

}

// Autocomplete turned the browser's autofill on or off and couldn't say what
// the input holds, which a password manager asks to know which box is which.
func TestAnInputNamesWhatItHoldsToTheBrowser(t *testing.T) {
	for want, input := range map[string]*fields.InputConcrete{
		"off":                     fields.NewInputConcrete("Name"),
		"on":                      fields.NewInputConcrete("Name").Autocomplete(),
		"username":                fields.NewInputConcrete("Name").Autocomplete("username"),
		"shipping street-address": fields.NewInputConcrete("Name").Autocomplete("shipping", "street-address"),
	} {
		var out bytes.Buffer
		if err := blockfields.NewInput(input).Component().Render(context.Background(), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		if values := regexp.MustCompile(`\sautocomplete="([^"]*)"`).FindAllStringSubmatch(out.String(), -1); len(values) != 1 || values[0][1] != want {
			t.Errorf("the input's autocomplete attributes are %q, want %q", values, want)
		}
	}
	if input := fields.NewInputConcrete("Name").Autocomplete("username").Autocomplete("off"); input.GetAutocomplete() != "off" {
		t.Errorf(`Autocomplete("off") left it %q`, input.GetAutocomplete())
	}
}
