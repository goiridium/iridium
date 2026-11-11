package components

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/enum"
)

// SpellCheckFn returning false left spell checking to the browser, which
// checks a textarea's spelling by default: the view could only say
// spellcheck when it was on. Whether spell checking was set, on or off, now
// reaches the view; unset, the browser still decides.
func TestTextAreaSpellCheckFnCanTurnSpellCheckingOff(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{
		FormSubmit: *ctxForm.NewFormSubmitContext[inputResolvableModel](
			httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), &inputResolvableModel{}, enum.FormOperationCreate, nil,
		),
	}
	for name, tc := range map[string]struct {
		textArea *TextAreaResolvable[inputResolvableModel, string]
		set, on  bool
	}{
		"unset":     {NewTextAreaResolvable[inputResolvableModel, string]("Notes"), false, false},
		"on":        {NewTextAreaResolvable[inputResolvableModel, string]("Notes").SpellCheck(), true, true},
		"fn, false": {NewTextAreaResolvable[inputResolvableModel, string]("Notes").SpellCheckFn(func(*ctxForm.Field[inputResolvableModel]) bool { return false }), true, false},
	} {
		concrete, err := bootstrap.ResolveConcreteWithContext[*TextAreaResolvable[inputResolvableModel, string], *TextAreaConcrete](ctx, resolvers.TextAreaResolver, tc.textArea)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if concrete.IsSpellCheckSet() != tc.set || concrete.IsSpellChecked() != tc.on {
			t.Errorf("%s: spell check set %t, on %t; want set %t, on %t", name, concrete.IsSpellCheckSet(), concrete.IsSpellChecked(), tc.set, tc.on)
		}
	}
}
