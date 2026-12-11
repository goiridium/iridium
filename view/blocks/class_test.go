package blocks

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/internal/apptest"
)

func TestMergeClass(t *testing.T) {
	class, rest := MergeClass("ir-image-column", templ.Attributes{"class": " thumb-large ", "alt": "x"})
	if class != "ir-image-column thumb-large" || rest["class"] != nil || rest["alt"] != "x" {
		t.Errorf("got %q, %v", class, rest)
	}
	if class, rest := MergeClass("base", templ.Attributes{"alt": "x"}); class != "base" || rest["alt"] != "x" {
		t.Errorf("without a class: got %q, %v", class, rest)
	}
	if class, _ := MergeClass("", templ.Attributes{"class": "thumb-large"}); class != "thumb-large" {
		t.Errorf("without a base: got %q", class)
	}
}

// An element renders one copy of an attribute: a user x-data was ignored on
// most elements that have their own, and replaced the repeater's component,
// which spread the user's attributes first. It is dropped, and asserts.
func TestWithoutOwnAttributeDropsTheUsersCopy(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	previousAsserts := logger.Asserts()
	t.Cleanup(func() { logger.SetAsserts(previousAsserts) })
	logger.SetAsserts(false)

	attrs := templ.Attributes{"x-data": "appState", "title": "x"}
	rest := WithoutOwnAttribute(attrs, "x-data", "A table")
	if _, kept := rest["x-data"]; kept || rest["title"] != "x" {
		t.Errorf("got %v", rest)
	}
	if attrs["x-data"] != "appState" {
		t.Error("the user's attributes were changed; they can be shared between renders")
	}
	if same := WithoutOwnAttribute(templ.Attributes{"title": "x"}, "x-data", "A table"); same["title"] != "x" {
		t.Errorf("without the attribute: got %v", same)
	}

	logger.SetAsserts(true)
	defer func() {
		if recover() == nil {
			t.Error("a user x-data should assert")
		}
	}()
	WithoutOwnAttribute(attrs, "x-data", "A table")
}
