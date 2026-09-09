package fields_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
	fields "github.com/iridiumgo/iridium/view/blocks/fields"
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
