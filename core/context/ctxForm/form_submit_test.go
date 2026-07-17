package ctxForm

import (
	"net/url"
	"testing"
)

func TestNewFormSubmitContextProvidesWritableData(t *testing.T) {
	ctx := NewFormSubmitContext[struct{}](nil, nil, nil, "create", nil)

	ctx.Data.Set("Name", "Iridium")

	if got := ctx.Data.Get("Name"); got != "Iridium" {
		t.Fatalf("expected writable form data, got %q", got)
	}
}

func TestNewFormSubmitContextWithTargetIDProvidesWritableData(t *testing.T) {
	ctx := NewFormSubmitContextWithTargetID[struct{}](nil, nil, nil, "edit", "42", nil)

	ctx.Data.Set("Name", "Iridium")

	if got := ctx.Data.Get("Name"); got != "Iridium" {
		t.Fatalf("expected writable form data, got %q", got)
	}
}

func TestReplaceDataNormalisesNilValues(t *testing.T) {
	ctx := NewFormSubmitContext[struct{}](nil, nil, nil, "create", nil)
	var replaced url.Values
	ctx.ReplaceDataFn = func(data url.Values) {
		replaced = data
	}

	ctx.ReplaceData(nil)
	ctx.Data.Set("Name", "Iridium")

	if replaced == nil {
		t.Fatal("expected lifecycle replacement data to be writable")
	}
	if got := replaced.Get("Name"); got != "Iridium" {
		t.Fatalf("expected context and lifecycle to share replacement data, got %q", got)
	}
}

func TestGetTypedSupportsNativeIntegerWidths(t *testing.T) {
	ctx := &Field[struct{}]{
		GetArrFn: func(path string, _ bool) ([]string, error) {
			if path == "Empty" {
				return []string{""}, nil
			}
			return []string{"255"}, nil
		},
	}

	unsigned, err := GetTyped[uint8](ctx, "Amount")
	if err != nil {
		t.Fatal(err)
	}
	if unsigned != 255 {
		t.Fatalf("expected uint8(255), got %d", unsigned)
	}

	nullable, err := GetTyped[*uint8](ctx, "Empty")
	if err != nil {
		t.Fatal(err)
	}
	if nullable != nil {
		t.Fatalf("expected nil *uint8, got %d", *nullable)
	}
}
