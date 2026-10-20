package components_test

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/form/options"
	"github.com/iridiumgo/iridium/core/formstate"
)

type singleLineModel struct {
	ID   uint
	Tags []string
}

func TestSelectSingleLineReachesTheRenderedSelect(t *testing.T) {
	batch.RegisterUserType[singleLineModel]()
	tests := map[string]struct {
		field *components.SelectResolvable[singleLineModel, []string]
		want  bool
	}{
		"wraps by default": {
			field: components.NewSelectResolvable[singleLineModel, string]("Tags").Multiple(),
		},
		"set before Multiple": {
			field: components.NewSelectResolvable[singleLineModel, string]("Tags").SingleLine().Multiple(),
			want:  true,
		},
		"per request": {
			field: components.NewSelectResolvable[singleLineModel, string]("Tags").Multiple().
				SingleLineFn(func(*ctxForm.Field[singleLineModel]) bool { return true }),
			want: true,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			definition := form.NewForm[singleLineModel](nil).Schema(test.field)
			ctx := ctxForm.NewFormSubmitContext[singleLineModel](
				httptest.NewRequest("GET", "/", nil),
				httptest.NewRecorder(),
				&singleLineModel{},
				enum.FormOperationCreate,
				nil,
			)
			state := formstate.NewWithIdentity(formstate.Identity{Operation: ctx.Operation, RecordID: ctx.TargetID})
			ctx.SetState(state)

			result, err := form.NewFormLifecycleManager(definition.Resolve(ctx), ctx, options.NewIgnoreAllFieldValidation(), state).RunLoadLifecycle()
			if err != nil {
				t.Fatal(err)
			}
			selectField, ok := result.FieldsMap["Tags"].(*components.SelectConcrete)
			if !ok {
				t.Fatalf("Tags resolved to %T", result.FieldsMap["Tags"])
			}
			if got := selectField.IsSingleLine(); got != test.want {
				t.Fatalf("IsSingleLine() = %v, want %v", got, test.want)
			}
		})
	}
}
