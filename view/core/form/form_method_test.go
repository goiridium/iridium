package form_test

import (
	"strings"
	"testing"
)

// A form the browser submits itself, before Iridium's scripts run or without
// them, was sent as a GET: the sign-in page's password went into the address.
func TestAFormTheBrowserSubmitsIsPosted(t *testing.T) {
	html := renderUnsavedChangesForm(t, false)
	start := strings.Index(html, "<form")
	if start < 0 {
		t.Fatalf("expected a form element, got %s", html)
	}
	tag := html[start : start+strings.Index(html[start:], ">")]
	if !strings.Contains(tag, `method="post"`) {
		t.Fatalf("expected the form to be posted when the browser submits it, got %s", tag)
	}
}
