package layout_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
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
	ctx := ctxform.NewFormSubmitContext(
		httptest.NewRequest(http.MethodGet, "/", nil),
		httptest.NewRecorder(),
		&renderIsolationModel{},
		enum.FormOperationEdit,
		nil,
	)
	state := formstate.NewWithIdentity(formstate.Identity{Operation: ctx.Operation, RecordID: ctx.TargetID})
	ctx.SetState(state)
	definition := form.New[renderIsolationModel](nil).Schema(fields...)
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
// renders are Go's fatal "concurrent map writes", which Recovery
// cannot catch: the process exits. Run with -race to also catch the
// concurrent writes directly.
func TestBroadcastFieldsDoNotWriteIntoSharedAttributes(t *testing.T) {
	configured := templ.Attributes{"data-test": "configured"}
	withAttributes := fields.NewInput[renderIsolationModel]("Name").
		Attributes(configured).
		Broadcast()
	withDefaults := fields.NewInput[renderIsolationModel]("Owner").Broadcast()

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

type repeaterLimitsModel struct {
	Name    string
	Owner   string
	General string
	Secret  string
	Items   []struct{ Text string }
}

func init() {
	batch.RegisterUserType[repeaterLimitsModel]()
}

// Per-card remove and duplicate buttons ignored the count limits: at MinCount
// remove still showed, and at MaxCount duplicate still showed. The server
// rejects both, and the client re-sends a rejected structural command with
// every later request, leaving the form stuck until it is reloaded.
func TestRepeaterCardControlsRespectCountLimits(t *testing.T) {
	cardControls := func(items int) (removable, duplicable []bool) {
		ctx := ctxform.NewFormSubmitContext(
			httptest.NewRequest(http.MethodGet, "/", nil),
			httptest.NewRecorder(),
			&repeaterLimitsModel{Items: make([]struct{ Text string }, items)},
			enum.FormOperationEdit,
			nil,
		)
		state := formstate.NewWithIdentity(formstate.Identity{Operation: ctx.Operation, RecordID: ctx.TargetID})
		ctx.SetState(state)
		definition := form.New[repeaterLimitsModel](nil).Schema(
			repeater.NewRepeater[repeaterLimitsModel]("Items").
				Deletable().Duplicable().MinCount(1).MaxCount(3).
				Schema(fields.NewInput[repeaterLimitsModel]("Text")),
		)
		manager := form.NewFormLifecycleManager(definition.Resolve(ctx), ctx, options.NewIgnoreAllFieldValidation(), state)
		result, err := manager.RunLoadLifecycle()
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range result.FieldsMap {
			if r, ok := f.(*repeater.RepeaterConcrete); ok {
				for _, c := range r.Fields {
					card := c.(*repeater.RepeaterCardConcrete)
					removable = append(removable, card.DeletableBool)
					duplicable = append(duplicable, card.DuplicableBool)
				}
			}
		}
		return removable, duplicable
	}

	removable, duplicable := cardControls(1)
	if len(removable) != 1 || removable[0] || !duplicable[0] {
		t.Fatalf("at MinCount: remove %v duplicate %v, want remove hidden and duplicate shown", removable, duplicable)
	}
	removable, duplicable = cardControls(2)
	if !removable[0] || !duplicable[0] {
		t.Fatalf("between the limits: remove %v duplicate %v, want both shown", removable, duplicable)
	}
	removable, duplicable = cardControls(3)
	if !removable[0] || duplicable[0] {
		t.Fatalf("at MaxCount: remove %v duplicate %v, want remove shown and duplicate hidden", removable, duplicable)
	}
}

// A form writes its route onto its fields. A copy of a repeater kept the
// registered fields of its rows, so two forms made from one definition and
// resolved at the same time could give their rows each other's route.
func TestACopiedLayoutHasFieldsOfItsOwn(t *testing.T) {
	type model = renderIsolationModel
	name := func() field.IFormFieldResolvable[model] { return fields.NewInput[model]("Name") }
	layouts := map[string]field.IFormFieldResolvable[model]{
		"grid":               layout.NewGrid[model]("Layout").Schema(name()),
		"fieldset":           layout.NewFieldSet[model]("Layout").Schema(name()),
		"card":               layout.NewCard[model]("Layout").Schema(name()),
		"tabs":               tabs.NewTabContainer[model]("Layout").Schema(tabs.NewTab[model]("Tab").Schema(name())),
		"wizard":             wizard.NewWizard[model]("Layout").Schema(wizard.NewWizardStep[model]("Step").Schema(name())),
		"repeater":           repeater.NewRepeater[model]("Layout").Schema(layout.NewFieldSet[model]("Row").Schema(name())),
		"key and value":      repeater.NewKeyValue[model]("Layout"),
		"displayed repeater": display.NewRepeater[model]("Layout").Schema(display.NewText[model]("Name")),
	}
	for kind, registered := range layouts {
		t.Run(kind, func(t *testing.T) {
			own := map[*field.FieldNode]bool{}
			collectNodes(registered.FieldNode(), own)
			if len(own) < 2 {
				t.Fatalf("the layout has %d nodes, want its fields too", len(own))
			}
			copied := map[*field.FieldNode]bool{}
			collectNodes(registered.Copy().FieldNode(), copied)
			if len(copied) != len(own) {
				t.Errorf("the copy has %d nodes, the layout %d", len(copied), len(own))
			}
			for node := range copied {
				if own[node] {
					t.Errorf("the copy shares the field %q", node.Name)
				}
			}
		})
	}
}

func collectNodes(node *field.FieldNode, into map[*field.FieldNode]bool) {
	into[node] = true
	for _, child := range node.Children() {
		collectNodes(child, into)
	}
}
