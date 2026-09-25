package layout_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/formstate"
)

type renderIsolationModel struct {
	Name    string
	Owner   string
	General string
	Secret  string
}

func init() {
	batch.RegisterUserType[renderIsolationModel]()
	defaults.RegisterDefaultViews()
}

// loadForm runs a form's load lifecycle, as a fill request does, and returns
// the resolved fields keyed by path.
func loadForm(t *testing.T, fields ...field.IFormFieldResolvable[renderIsolationModel]) map[string]field.IField {
	t.Helper()
	ctx := ctxForm.NewFormSubmitContext(
		httptest.NewRequest(http.MethodGet, "/", nil),
		httptest.NewRecorder(),
		&renderIsolationModel{},
		enum.FormOperationEdit,
		nil,
	)
	state := formstate.NewWithIdentity(formstate.Identity{Operation: ctx.Operation, RecordID: ctx.TargetID})
	ctx.SetState(state)
	definition := form.NewForm[renderIsolationModel](nil).Schema(fields...)
	manager := form.NewFormLifecycleManager(definition.Resolve(ctx), ctx, options.NewIgnoreAllFieldValidation(), state)
	result, err := manager.RunLoadLifecycle()
	if err != nil {
		t.Fatal(err)
	}
	return result.FieldsMap
}

// Broadcast() wrote "data-broadcast" into the field's configured attribute
// map, and every field starts with one shared empty map, so every render of a
// broadcasting field wrote into state shared by all requests. Two concurrent
// renders are Go's fatal "concurrent map writes", which RecoveryMiddleware
// cannot catch: the process exits. Run with -race to also catch the
// concurrent writes directly.
func TestBroadcastFieldsDoNotWriteIntoSharedAttributes(t *testing.T) {
	configured := templ.Attributes{"data-test": "configured"}
	withAttributes := components.NewInputResolvable[renderIsolationModel, string]("Name").
		Attributes(configured).
		Broadcast()
	withDefaults := components.NewInputResolvable[renderIsolationModel, string]("Owner").Broadcast()

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			resolved := loadForm(t, withAttributes, withDefaults)
			for _, path := range []string{"Name", "Owner"} {
				if got := resolved[path].GetAttributes()["data-broadcast"]; got != "true" {
					t.Errorf("%s: data-broadcast = %v, want true", path, got)
				}
			}
			if got := resolved["Name"].GetAttributes()["data-test"]; got != "configured" {
				t.Errorf("configured attribute lost: %v", got)
			}
		})
	}
	wg.Wait()

	if _, written := configured["data-broadcast"]; written || len(configured) != 1 {
		t.Fatalf("render wrote into the configured Attributes map: %v", configured)
	}
	if shared := withDefaults.AttributesMap.StaticValue; len(shared) != 0 {
		t.Fatalf("render wrote into the field's shared default attributes: %v", shared)
	}
}
