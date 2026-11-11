package modal

import (
	"bytes"
	stdcontext "context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/form"
)

// renderModalChrome renders the modal's wrapper and header. The form inside
// needs a resolved form, which these tests don't build, so its failure is
// ignored: templ writes to a bytes.Buffer as it goes, so what came before it
// is kept.
func renderModalChrome(m *ModalForm) (html string) {
	var out bytes.Buffer
	defer func() {
		_ = recover()
		html = out.String()
	}()
	_ = m.Component().Render(stdcontext.Background(), &out)
	return out.String()
}

// A form modal without a title started its form right at the dialog's top,
// beside the close button, and one with only a size showed an empty header
// with its border. A headless modal is marked so its content starts below
// the close button, and the header shows only with a title or description.
func TestModalFormHeader(t *testing.T) {
	for name, tc := range map[string]struct {
		header     *form.ModalHeader
		wantHeader bool
	}{
		"no header":          {nil, false},
		"only a size":        {&form.ModalHeader{Size: "lg"}, false},
		"a title":            {&form.ModalHeader{Title: "Approve order"}, true},
		"only a description": {&form.ModalHeader{Description: "Check the totals first."}, true},
	} {
		t.Run(name, func(t *testing.T) {
			html := renderModalChrome(&ModalForm{FormConcrete: &form.FormConcrete{ModalHeaderObj: tc.header}})
			if hasHeader := strings.Contains(html, "data-form-modal-header"); hasHeader != tc.wantHeader {
				t.Fatalf("header rendered: %v, want %v: %s", hasHeader, tc.wantHeader, html)
			}
			if headless := strings.Contains(html, "data-form-modal-headless"); headless == tc.wantHeader {
				t.Fatalf("marked headless: %v, want %v: %s", headless, !tc.wantHeader, html)
			}
		})
	}
}
