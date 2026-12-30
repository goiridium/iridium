package form_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	coreform "github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium/id"
	formview "github.com/goiridium/iridium/view/core/form"
)

// The form state coordinator (form_state.js) reads this mark to start a
// create form's layouts over when the form comes back fresh after a save.
func TestFormMarksTheDraftOfACreateForm(t *testing.T) {
	for _, creates := range []bool{true, false} {
		var output strings.Builder
		component := formview.NewForm(&coreform.FormConcrete{
			FEIDable:         id.StaticFEIDable("city-form"),
			StateCreatesBool: creates,
		})
		if err := component.Component().Render(context.Background(), &output); err != nil {
			t.Fatalf("render form: %v", err)
		}
		if want := fmt.Sprintf(`data-iridium-state-creates="%t"`, creates); !strings.Contains(output.String(), want) {
			t.Errorf("expected the form to contain %q", want)
		}
	}
}
