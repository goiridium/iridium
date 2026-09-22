package form_test

import (
	"context"
	"strings"
	"testing"

	coreform "github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/iridium/id"
	formview "github.com/iridiumgo/iridium/view/core/form"
)

func renderUnsavedChangesForm(t *testing.T, warn bool) string {
	t.Helper()
	var output strings.Builder
	component := formview.NewForm(&coreform.FormConcrete{
		FEIDable:                 id.StaticFEIDable("unsaved-form"),
		WarnOnUnsavedChangesBool: warn,
	})
	if err := component.Component().Render(context.Background(), &output); err != nil {
		t.Fatalf("render form: %v", err)
	}
	return output.String()
}

// The browser only protects forms carrying data-iridium-unsaved-changes, and
// the Alpine component only tracks edits when its third argument is true.
func TestOptedInFormRendersUnsavedChangesProtection(t *testing.T) {
	html := renderUnsavedChangesForm(t, true)
	for _, expected := range []string{
		`data-iridium-unsaved-changes="true"`,
		`data-iridium-form-dirty="false"`,
		`global_form([], {}, true)`,
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected opted-in form to contain %q", expected)
		}
	}
}

func TestOptedOutFormRendersNoUnsavedChangesProtection(t *testing.T) {
	html := renderUnsavedChangesForm(t, false)
	for _, unexpected := range []string{
		`data-iridium-unsaved-changes`,
		`data-iridium-form-dirty`,
	} {
		if strings.Contains(html, unexpected) {
			t.Errorf("expected opted-out form not to contain %q", unexpected)
		}
	}
	if !strings.Contains(html, `global_form([], {}, false)`) {
		t.Error("expected opted-out form to disable unsaved-change tracking in Alpine")
	}
}
