package fields

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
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
	if !strings.Contains(markup, `x-for="key in keys.slice(1)"`) {
		t.Fatalf("expected repeated hidden inputs to use stable direct x-for rendering, got %s", markup)
	}
}
