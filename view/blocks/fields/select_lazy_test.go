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
