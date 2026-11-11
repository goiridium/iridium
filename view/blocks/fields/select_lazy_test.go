package fields

import (
	"bytes"
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/field/components"
)

func TestSelectPopoverIsCreatedOnlyWhileOpen(t *testing.T) {
	var output bytes.Buffer
	component := NewSelect(components.NewSelectConcrete("status")).Component()
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatalf("render select: %v", err)
	}

	markup := output.String()
	lazy := strings.Index(markup, `<template x-if="rendered">`)
	teleport := strings.Index(markup, `<template x-teleport="body">`)
	if lazy == -1 || teleport == -1 || lazy > teleport {
		t.Fatalf("expected the select teleport to be nested inside a lazy template, got %s", markup)
	}
	if !strings.Contains(markup, `x-show="open"`) {
		t.Fatalf("expected the lazily mounted select popover to have a separate visibility state, got %s", markup)
	}
}

func TestSelectTriggerDoesNotNestInteractiveButtons(t *testing.T) {
	var output bytes.Buffer
	component := NewSelect(components.NewSelectConcrete("status").Multiple()).Component()
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatalf("render select: %v", err)
	}

	markup := output.String()
	if !strings.Contains(markup, `<div class="ir-select-trigger multi"`) {
		t.Fatalf("expected a non-button trigger wrapper for the multi-select, got %s", markup)
	}
	if strings.Contains(markup, `<button type="button" class="ir-select-trigger`) {
		t.Fatalf("expected the trigger not to contain nested interactive buttons, got %s", markup)
	}
	if strings.Contains(markup, `<template x-if="index > 0">`) {
		t.Fatalf("expected repeated hidden inputs not to use nested x-if state, got %s", markup)
	}
	if strings.Contains(markup, `x-for="key in keys.slice(1)"`) {
		t.Fatalf("expected repeated hidden inputs to be server rendered, got %s", markup)
	}
}

// A live response is the accepted form state snapshot, so every selected key
// has to be present in the markup rather than created later by Alpine.
func TestSelectRendersEveryRepeatedHiddenInput(t *testing.T) {
	concrete := components.NewSelectConcrete("HeadEnds").Multiple()
	concrete.AlpineKeysArr = []string{"0", "1", "1", "", "2"}

	var output bytes.Buffer
	if err := NewSelect(concrete).Component().Render(context.Background(), &output); err != nil {
		t.Fatalf("render select: %v", err)
	}

	markup := output.String()
	// A bare concrete posts under its name.
	for i, key := range []string{"1", "2"} {
		if strings.Count(markup, `value="`+key+`" data-iridium-multiple data-select-extra-input>`) != 1 {
			t.Fatalf("expected exactly one repeated input for %q, got %s", key, markup)
		}
		if !strings.Contains(markup, `<input hidden id="HeadEnds-`+strconv.Itoa(i+1)+`" name="HeadEnds" value="`+key+`"`) {
			t.Fatalf("expected repeated input HeadEnds-%d to hold %q, got %s", i+1, key, markup)
		}
	}
	if strings.Count(markup, "data-select-extra-input") != 2 {
		t.Fatalf("expected duplicate and empty keys to be skipped, got %s", markup)
	}
	if strings.Contains(markup, `value="0" data-iridium-multiple data-select-extra-input`) {
		t.Fatalf("expected the primary key to stay on the primary input, got %s", markup)
	}
}

func TestSelectHiddenKeys(t *testing.T) {
	primary, extras := selectHiddenKeys([]string{"", "a", "b", "a", "c"})
	if primary != "a" || strings.Join(extras, ",") != "b,c" {
		t.Fatalf("got primary %q extras %v", primary, extras)
	}
	primary, extras = selectHiddenKeys(nil)
	if primary != "" || len(extras) != 0 {
		t.Fatalf("got primary %q extras %v for no keys", primary, extras)
	}
}

// The select popover always had data-scrollable, so Scrollable() and the
// filter's NoScroll() did nothing. It follows the setting, which defaults to
// scrolling.
func TestSelectPopoverScrollsOnlyWhenSet(t *testing.T) {
	for name, tc := range map[string]struct {
		scrollable bool
		want       bool
	}{"default": {true, true}, "no scroll": {false, false}} {
		concrete := components.NewSelectConcrete("status")
		if !tc.scrollable {
			concrete.ScrollableBool = false
		}
		var output bytes.Buffer
		if err := NewSelect(concrete).Component().Render(context.Background(), &output); err != nil {
			t.Fatalf("render select: %v", err)
		}
		if got := strings.Contains(output.String(), "data-scrollable"); got != tc.want {
			t.Errorf("%s: data-scrollable %t, want %t", name, got, tc.want)
		}
	}
}
