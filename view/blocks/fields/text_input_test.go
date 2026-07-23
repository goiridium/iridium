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
