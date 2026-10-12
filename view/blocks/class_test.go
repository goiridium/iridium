package blocks

import (
	"testing"

	"github.com/a-h/templ"
)

func TestMergeClass(t *testing.T) {
	class, rest := MergeClass("ir-image-column", templ.Attributes{"class": " w-16 ", "alt": "x"})
	if class != "ir-image-column w-16" || rest["class"] != nil || rest["alt"] != "x" {
		t.Errorf("got %q, %v", class, rest)
	}
	if class, rest := MergeClass("base", templ.Attributes{"alt": "x"}); class != "base" || rest["alt"] != "x" {
		t.Errorf("without a class: got %q, %v", class, rest)
	}
	if class, _ := MergeClass("", templ.Attributes{"class": "w-16"}); class != "w-16" {
		t.Errorf("without a base: got %q", class)
	}
}
