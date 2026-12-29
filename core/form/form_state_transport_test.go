package form

import (
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
)

type nonRetainedFormModel struct {
	Secret string
}

func contractField(path, control, omission string, values []string, parameters map[string]string) formstate.FieldContract {
	return formstate.FieldContract{
		Path:                       path,
		ControlName:                control,
		Omission:                   omission,
		Codec:                      "string",
		CodecVersion:               "1",
		BrowserFingerprint:         formstate.BrowserFingerprint(values),
		AcceptedBrowserFingerprint: formstate.BrowserFingerprint(values),
		Parameters:                 parameters,
	}
}

func newStructuralState(t *testing.T, minCount, maxCount int, add, remove, duplicate, reorder bool) *formstate.State {
	t.Helper()
	state := formstate.New()
	if err := state.SetCollection("items", []string{"item-a", "item-b"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetPresent("items[0].name", []string{"first"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetPresent("items[1].name", []string{"second"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetSubmissionContract(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields: []formstate.FieldContract{{
			Path: "items", Omission: formstate.OmissionAccept, Codec: "repeater/v1", CodecVersion: "1",
			BrowserFingerprint:         formstate.BrowserFingerprint(nil),
			AcceptedBrowserFingerprint: formstate.BrowserFingerprint(nil),
			Parameters: map[string]string{
				"min": strconv.Itoa(minCount), "max": strconv.Itoa(maxCount),
				"add": strconv.FormatBool(add), "remove": strconv.FormatBool(remove),
				"duplicate": strconv.FormatBool(duplicate), "reorder": strconv.FormatBool(reorder),
			},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	return state
}

func TestCompleteSubmissionUsesTheAuthenticatedPreviousRenderContract(t *testing.T) {
	state := formstate.NewWithIdentity(formstate.Identity{FormID: "form", Operation: "edit"})
	if err := state.SetPresent("name", []string{"old"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetSubmissionContract(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields: []formstate.FieldContract{
			contractField("name", "name-control", formstate.OmissionAccept, []string{"old"}, nil),
			contractField("locked", "locked", formstate.OmissionReject, []string{"fixed"}, nil),
		},
	}); err != nil {
		t.Fatal(err)
	}

	changed, err := applyCompleteSubmission(formstate.DefaultLimits(), state, map[string][]string{
		"name-control": {"new"}, "locked": {"fixed"},
	}, formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Touched: []string{"name"}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(changed, []string{"name"}) {
		t.Fatalf("changed paths = %v", changed)
	}
	value, ok := state.Get("name")
	if !ok || !reflect.DeepEqual(value.Values(), []string{"new"}) || !state.IsTouched("name") {
		t.Fatalf("complete submission was not applied through the logical contract: %#v, touched=%v", value, state.IsTouched("name"))
	}
	updatedContract := state.SubmissionContract()
	updatedContract.Fields[0].BrowserFingerprint = formstate.BrowserFingerprint([]string{"new"})
	updatedContract.Fields[0].AcceptedBrowserFingerprint = formstate.BrowserFingerprint([]string{"new"})
	if err := state.SetSubmissionContract(updatedContract); err != nil {
		t.Fatal(err)
	}

	unchanged, err := applyCompleteSubmission(formstate.DefaultLimits(), state, map[string][]string{
		"name-control": {"new"}, "locked": {"fixed"},
	}, formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion})
	if err != nil {
		t.Fatal(err)
	}
	if len(unchanged) != 0 {
		t.Fatalf("unchanged control was treated as an edit: %v", unchanged)
	}
	if _, err := applyCompleteSubmission(formstate.DefaultLimits(), state, map[string][]string{"locked": {"forged"}}, formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion}); err == nil {
		t.Fatal("expected a disabled field change to be rejected")
	}
	if _, err := applyCompleteSubmission(formstate.DefaultLimits(), state, map[string][]string{"unknown": {"forged"}}, formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion}); err == nil {
		t.Fatal("expected an undeclared field to be rejected")
	}
}

func TestCompleteSubmissionDoesNotClearAbsentNonEditableControls(t *testing.T) {
	tests := []struct {
		name          string
		omission      string
		browserValues []string
	}{
		{name: "hidden", omission: formstate.OmissionRetain, browserValues: nil},
		{name: "disabled", omission: formstate.OmissionReject, browserValues: []string{"true"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := formstate.New()
			if err := state.SetPresent("ChannelSel", []string{"true"}); err != nil {
				t.Fatal(err)
			}
			if err := state.SetSubmissionContract(formstate.SubmissionContract{
				SchemaVersion: formstate.SubmissionContractVersion,
				Fields: []formstate.FieldContract{contractField(
					"ChannelSel",
					"ChannelSel",
					tt.omission,
					tt.browserValues,
					map[string]string{"missing": "empty", "switch": "true"},
				)},
			}); err != nil {
				t.Fatal(err)
			}

			changed, err := applyCompleteSubmission(formstate.DefaultLimits(), state, url.Values{}, formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion})
			if err != nil {
				t.Fatalf("absent %s control was rejected: %v", tt.name, err)
			}
			if len(changed) != 0 {
				t.Fatalf("absent %s control changed paths = %v", tt.name, changed)
			}
			value, ok := state.Get("ChannelSel")
			if !ok || !reflect.DeepEqual(value.Values(), []string{"true"}) {
				t.Fatalf("absent %s control cleared state: %#v", tt.name, value)
			}
		})
	}
}

func TestUnswappedResponseAcknowledgesTheSubmittedBrowserProjection(t *testing.T) {
	state := formstate.New()
	if err := state.SetPresent("name", []string{"Bob"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetSubmissionContract(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields:        []formstate.FieldContract{contractField("name", "name", formstate.OmissionAccept, []string{"Alice"}, nil)},
	}); err != nil {
		t.Fatal(err)
	}

	if err := acknowledgeSubmittedBrowserValues(state, url.Values{"name": {"Bob"}}); err != nil {
		t.Fatal(err)
	}
	unchanged, err := applyCompleteSubmission(formstate.DefaultLimits(), state, url.Values{"name": {"Bob"}}, formstate.SubmissionMeta{})
	if err != nil {
		t.Fatal(err)
	}
	if len(unchanged) != 0 {
		t.Fatalf("acknowledged browser echo was treated as a change: %v", unchanged)
	}
	value, _ := state.Get("name")
	if !reflect.DeepEqual(value.Values(), []string{"Bob"}) {
		t.Fatalf("server-derived value was overwritten by an acknowledged echo: %#v", value)
	}
}

// A control that sends nothing while it is empty is an echo as well, when it
// sends nothing again: what a callback set in the meantime stays.
func TestUnswappedResponseAcknowledgesAControlThatSendsNothing(t *testing.T) {
	for name, parameters := range map[string]map[string]string{
		"switch": {"missing": "empty", "switch": "true"},
		"select": {"missing": "empty", "multiple": "true"},
	} {
		t.Run(name, func(t *testing.T) {
			rendered := map[string][]string{"switch": {"false"}, "select": {}}[name]
			state := formstate.New()
			if err := state.SetPresent("field", []string{"true"}); err != nil {
				t.Fatal(err)
			}
			if err := state.SetSubmissionContract(formstate.SubmissionContract{
				SchemaVersion: formstate.SubmissionContractVersion,
				Fields:        []formstate.FieldContract{contractField("field", "field", formstate.OmissionAccept, rendered, parameters)},
			}); err != nil {
				t.Fatal(err)
			}
			if err := acknowledgeSubmittedBrowserValues(state, url.Values{}); err != nil {
				t.Fatal(err)
			}
			changed, err := applyCompleteSubmission(formstate.DefaultLimits(), state, url.Values{}, formstate.SubmissionMeta{})
			if err != nil || len(changed) != 0 {
				t.Fatalf("changed %v, error %v; want no change", changed, err)
			}
			if value, _ := state.Get("field"); !reflect.DeepEqual(value.Values(), []string{"true"}) {
				t.Fatalf("the field holds %#v, want what the callback set", value.Values())
			}
		})
	}
}

func TestNonRetainedPasswordIsNotRenderedOrCheckpointed(t *testing.T) {
	ctx := ctxform.NewFormSubmitContext[nonRetainedFormModel](
		httptest.NewRequest("GET", "/secret", nil),
		httptest.NewRecorder(), nil, "create", nil,
	)
	definition := New[nonRetainedFormModel](nil).
		Operation("create").
		Schema(fields.NewInput[nonRetainedFormModel]("Secret").Password()).
		Resolve(ctx)
	state := formstate.New()
	if err := state.SetPresent("Secret", []string{"server-secret"}); err != nil {
		t.Fatal(err)
	}
	manager := NewFormLifecycleManager(definition, ctx, options.NewIgnoreAllFieldValidation(), state)
	manager.markStateCanonical()
	result := manager.resolveForm()
	if got := result.FieldsMap["Secret"].GetValue(); !reflect.DeepEqual(got, []string{"server-secret"}) {
		t.Fatalf("test setup did not resolve the password value: %#v", got)
	}
	if err := manager.SetStateContract(result); err != nil {
		t.Fatal(err)
	}
	if got := result.FieldsMap["Secret"].GetValue(); len(got) != 0 {
		t.Fatalf("password value was left in the render projection: %#v", got)
	}
	if _, ok := state.Get("Secret"); ok {
		t.Fatal("password value was retained in draft state")
	}
	contract := state.SubmissionContract()
	if len(contract.Fields) != 1 || contract.Fields[0].Parameters["retain"] != "false" {
		t.Fatalf("password retention policy was not recorded: %#v", contract.Fields)
	}
	emptyFingerprint := formstate.BrowserFingerprint([]string{""})
	if contract.Fields[0].BrowserFingerprint != emptyFingerprint || contract.Fields[0].AcceptedBrowserFingerprint != emptyFingerprint {
		t.Fatal("password comparison metadata differs from the empty rendered input")
	}
}

func TestCompleteSubmissionPreservesExplicitEmptyAndNullWhenUnchanged(t *testing.T) {
	state := formstate.New()
	if err := state.SetNull("nullable"); err != nil {
		t.Fatal(err)
	}
	if err := state.SetPresent("name", []string{"old"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetSubmissionContract(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields: []formstate.FieldContract{
			contractField("nullable", "nullable", formstate.OmissionAccept, []string{""}, nil),
			contractField("name", "name", formstate.OmissionAccept, []string{"old"}, map[string]string{"missing": "empty"}),
		},
	}); err != nil {
		t.Fatal(err)
	}
	if changed, err := applyCompleteSubmission(formstate.DefaultLimits(), state, map[string][]string{"name": {""}, "nullable": {""}}, formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion}); err != nil {
		t.Fatal(err)
	} else if !reflect.DeepEqual(changed, []string{"name"}) {
		t.Fatalf("empty control changed paths = %v", changed)
	}
	value, _ := state.Get("name")
	if !value.IsPresent() || !reflect.DeepEqual(value.Values(), []string{""}) {
		t.Fatalf("explicit empty was not retained: %#v", value)
	}
	value, _ = state.Get("nullable")
	if !value.IsNull() {
		t.Fatalf("unchanged null was converted: %#v", value)
	}
}

func TestCompleteSubmissionRejectsMissingRequiredScalar(t *testing.T) {
	state := formstate.New()
	if err := state.SetPresent("name", []string{"old"}); err != nil {
		t.Fatal(err)
	}
	if err := state.SetSubmissionContract(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields:        []formstate.FieldContract{contractField("name", "name", formstate.OmissionAccept, []string{"old"}, nil)},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := applyCompleteSubmission(formstate.DefaultLimits(), state, map[string][]string{}, formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion}); err == nil {
		t.Fatal("missing scalar was accepted")
	}
}

func TestStructuralCommandsKeepServerOwnedIdentityAndRemoveRowsCleanly(t *testing.T) {
	t.Run("add issues a server identity", func(t *testing.T) {
		state := newStructuralState(t, 0, 3, true, true, true, true)
		if applied, _, err := applyStructuralCommands(state, []formstate.StructuralCommand{{Type: formstate.StructuralCommandAdd, Path: "items"}}, structuralPolicy{}); err != nil || len(applied) != 1 {
			t.Fatal(err)
		}
		collection, ok := state.Collection("items")
		if !ok || collection.Len() != 3 || collection.IDs()[2] == "" {
			t.Fatalf("unexpected collection after add: %#v", collection)
		}
	})

	t.Run("remove compacts values and touched paths", func(t *testing.T) {
		state := newStructuralState(t, 0, 3, true, true, true, true)
		if err := state.Touch("items[1].name"); err != nil {
			t.Fatal(err)
		}
		if applied, _, err := applyStructuralCommands(state, []formstate.StructuralCommand{{Type: formstate.StructuralCommandRemove, Path: "items", ItemID: "item-a"}}, structuralPolicy{}); err != nil || len(applied) != 1 {
			t.Fatal(err)
		}
		collection, _ := state.Collection("items")
		if !reflect.DeepEqual(collection.IDs(), []string{"item-b"}) {
			t.Fatalf("unexpected collection after remove: %#v", collection.IDs())
		}
		value, ok := state.Get("items[0].name")
		if !ok || !reflect.DeepEqual(value.Values(), []string{"second"}) || !state.IsTouched("items[0].name") {
			t.Fatalf("removed item left values or touched state misaligned: value=%#v touched=%v", value, state.IsTouched("items[0].name"))
		}
		if _, ok := state.Get("items[1].name"); ok {
			t.Fatal("removed item left an indexed value behind")
		}
	})

	t.Run("reorder follows identity", func(t *testing.T) {
		state := newStructuralState(t, 0, 3, true, true, true, true)
		if applied, _, err := applyStructuralCommands(state, []formstate.StructuralCommand{{Type: formstate.StructuralCommandReorder, Path: "items", Order: []string{"item-b", "item-a"}}}, structuralPolicy{}); err != nil || len(applied) != 1 {
			t.Fatal(err)
		}
		value, ok := state.Get("items[0].name")
		if !ok || !reflect.DeepEqual(value.Values(), []string{"second"}) {
			t.Fatalf("reorder did not move the value: %#v", value)
		}
	})
}

func TestStructuralCommandsRejectForgedIdentityOrCapability(t *testing.T) {
	tests := []struct {
		name    string
		state   func(*testing.T) *formstate.State
		command formstate.StructuralCommand
	}{
		{"unknown item removal", func(t *testing.T) *formstate.State { return newStructuralState(t, 0, 3, true, true, true, true) }, formstate.StructuralCommand{Type: formstate.StructuralCommandRemove, Path: "items", ItemID: "forged"}},
		{"incomplete reorder", func(t *testing.T) *formstate.State { return newStructuralState(t, 0, 3, true, true, true, true) }, formstate.StructuralCommand{Type: formstate.StructuralCommandReorder, Path: "items", Order: []string{"item-a", "forged"}}},
		{"add beyond maximum", func(t *testing.T) *formstate.State { return newStructuralState(t, 0, 2, true, true, true, true) }, formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "items"}},
		{"remove at minimum", func(t *testing.T) *formstate.State { return newStructuralState(t, 2, 3, true, true, true, true) }, formstate.StructuralCommand{Type: formstate.StructuralCommandRemove, Path: "items", ItemID: "item-a"}},
		{"capability denied", func(t *testing.T) *formstate.State { return newStructuralState(t, 0, 3, false, true, true, true) }, formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "items"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := test.state(t)
			before, _ := state.Collection("items")
			applied, leftOut, err := applyStructuralCommands(state, []formstate.StructuralCommand{test.command}, structuralPolicy{})
			if err != nil || len(applied) != 0 || len(leftOut) != 1 {
				t.Fatalf("applied %v, left out %v (%v), want the command left out", applied, leftOut, err)
			}
			after, _ := state.Collection("items")
			if !reflect.DeepEqual(after.IDs(), before.IDs()) {
				t.Fatalf("rejected command mutated collection: before=%v after=%v", before.IDs(), after.IDs())
			}
		})
	}
}

func TestStructuralCommandMatchesTrigger(t *testing.T) {
	command := func(commandType formstate.StructuralCommandType, path string) formstate.StructuralCommand {
		return formstate.StructuralCommand{Type: commandType, Path: path}
	}
	tests := []struct {
		name     string
		trigger  string
		commands []formstate.StructuralCommand
		want     bool
	}{
		{"matching reorder", "items", []formstate.StructuralCommand{command(formstate.StructuralCommandReorder, "items")}, true},
		{"matching add", "items", []formstate.StructuralCommand{command(formstate.StructuralCommandAdd, "items")}, true},
		{"unrelated repeater", "items", []formstate.StructuralCommand{command(formstate.StructuralCommandReorder, "other")}, false},
		{"non structural command", "items", []formstate.StructuralCommand{{Type: "save", Path: "items"}}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := structuralCommandMatchesTrigger(test.trigger, test.commands); got != test.want {
				t.Fatalf("structuralCommandMatchesTrigger(%q, %v) = %v, want %v", test.trigger, test.commands, got, test.want)
			}
		})
	}
}

func TestValidateStateSchemaCompatibilityRequiresDeclaredDormantFields(t *testing.T) {
	current := formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields:        []formstate.FieldContract{contractField("name", "name", formstate.OmissionAccept, nil, nil)},
	}
	if err := validateStateSchemaCompatibility(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields:        []formstate.FieldContract{contractField("hidden", "hidden", formstate.OmissionRetain, nil, nil)},
	}, current); err == nil {
		t.Fatal("retained state must not survive without a current dormant declaration")
	}
	if err := validateStateSchemaCompatibilityWithDormant(formstate.SubmissionContract{
		SchemaVersion: formstate.SubmissionContractVersion,
		Fields:        []formstate.FieldContract{contractField("hidden", "hidden", formstate.OmissionAccept, nil, nil)},
	}, current, map[string]struct{}{"hidden": {}}); err != nil {
		t.Fatalf("declared dormant field should be allowed: %v", err)
	}
}
