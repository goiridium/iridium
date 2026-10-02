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

// The Alpine CSP build's parser doesn't decode \u escapes, so JSON in the
// form's x-data must not use them: a record ID "R&D" arrived as "Ru0026D"
// and the form ignored changes to its own record.
func TestFormWritesItsRecordWithoutUnicodeEscapes(t *testing.T) {
	var output strings.Builder
	component := formview.NewForm(&coreform.FormConcrete{
		FEIDable:            id.StaticFEIDable("record-form"),
		RecordIDStr:         "R&D",
		RecordInstanceIDStr: "<instance>",
		TouchedFields:       []string{"Notes&Links"},
	})
	if err := component.Component().Render(context.Background(), &output); err != nil {
		t.Fatalf("render form: %v", err)
	}
	html := output.String()
	if strings.Contains(html, `\u00`) {
		t.Fatalf("expected no unicode escapes in the form's Alpine expression, got %s", html)
	}
	for _, expected := range []string{
		`&#34;recordId&#34;:&#34;R&amp;D&#34;`,
		`&#34;instanceId&#34;:&#34;&lt;instance&gt;&#34;`,
		`global_form([&#34;Notes&amp;Links&#34;], `,
	} {
		if !strings.Contains(html, expected) {
			t.Errorf("expected the form to contain %q", expected)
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
