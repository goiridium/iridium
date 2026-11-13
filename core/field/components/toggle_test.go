package components_test

import (
	"testing"

	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field/components"
)

type toggleModel struct {
	ID   uint
	Name string
}

// Every on/off builder takes an optional bool: no argument turns it on, false
// turns it off again.
func TestTogglesTakeAnOptionalBool(t *testing.T) {
	ctx := &ctxForm.Field[toggleModel]{}

	field := components.NewInputResolvable[toggleModel]("Name").Disabled().Disabled(false).Hidden(false).ReadOnly(true)
	if field.DisabledBool.Get(ctx) || field.HiddenBool.Get(ctx) || !field.ReadOnlyBool.Get(ctx) {
		t.Errorf("Disabled(false), Hidden(false), ReadOnly(true) gave disabled=%v hidden=%v readOnly=%v",
			field.DisabledBool.Get(ctx), field.HiddenBool.Get(ctx), field.ReadOnlyBool.Get(ctx))
	}
	if !components.NewInputResolvable[toggleModel]("Name").Visible(false).HiddenBool.Get(ctx) {
		t.Error("Visible(false) left the field visible")
	}
	if spans := components.NewInputResolvable[toggleModel]("Name").ColumnSpanFull().ColumnSpanFull(false).ColumnSpanMap.Get(ctx); spans != nil {
		t.Errorf("ColumnSpanFull(false) left span %v, want the default", spans)
	}
	live := components.NewInputResolvable[toggleModel]("Name").LiveOnBlur().LiveOnBlur(false)
	if live.LiveBool.Get(ctx) || live.LiveOnBlurBool.Get(ctx) {
		t.Error("LiveOnBlur(false) left the field live")
	}
}

func TestRequiredFalseLeavesAFieldOptional(t *testing.T) {
	ctx := &ctxForm.Field[toggleModel]{}
	field := components.NewInputResolvable[toggleModel]("Name").Required().Required(false)
	if field.RequiredBool.Get(ctx) {
		t.Error("Required(false) still marks the field required")
	}
	for _, rule := range field.ValidationRulesArr {
		if rule.CurrentlyRequired {
			t.Fatal("Required(false) kept the required rule")
		}
	}
	if !components.NewInputResolvable[toggleModel]("Name").Required(true).RequiredBool.Get(ctx) {
		t.Error("Required(true) didn't mark the field required")
	}
}

func TestNativeFalseKeepsIridiumsSelect(t *testing.T) {
	if components.NewSelectResolvable[toggleModel]("Name").Native().Native(false).NativeBool {
		t.Error("Native(false) left the select native")
	}
}
