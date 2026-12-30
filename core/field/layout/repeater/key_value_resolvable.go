package repeater

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"golang.org/x/text/unicode/norm"
)

// The names of a row's fields, which are those of collections.Pair.
const (
	keyValueKeyName   = "Key"
	keyValueValueName = "Value"
)

// KeyValueResolvable edits an ordered list of string pairs, one row per pair:
// a key input and a value input. It round-trips into a
// []collections.Pair[string, string] on the model, which keeps the rows in the
// order they are shown. Store it in one column with `gorm:"serializer:json"`.
//
// Every row needs a key, and a key used by an earlier row is refused. Rows can
// be added and deleted by default; Reorderable lets the user drag them.
//
// The rows are a repeater's rows: they are added, removed and reordered on the
// server, and each keeps its identity across reorders. Like a repeater, a
// key-value field can't sit inside a repeater.
type KeyValueResolvable[T core.Model] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	KeyLabelStr     tools.Resolvable[*ctxform.Field[T], string]
	ValueLabelStr   tools.Resolvable[*ctxform.Field[T], string]
	AddLabelStr     tools.Resolvable[*ctxform.Field[T], string]
	DeletableBool   tools.Resolvable[*ctxform.Field[T], bool]
	ReorderableBool tools.Resolvable[*ctxform.Field[T], bool]
	MaxRowCount     tools.Resolvable[*ctxform.FormSubmit[T], int]
	MinRowCount     tools.Resolvable[*ctxform.FormSubmit[T], int]
	// keyField and valueField are the inputs every row copies.
	keyField   *fields.InputResolvable[T]
	valueField *fields.InputResolvable[T]
}

func NewKeyValue[T core.Model](name string) *KeyValueResolvable[T] {
	RegisterKeyValueResolvers[T]()
	kv := &KeyValueResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
		DeletableBool:                 tools.Resolvable[*ctxform.Field[T], bool]{StaticValue: true, IsStatic: true},
		MaxRowCount:                   tools.Resolvable[*ctxform.FormSubmit[T], int]{StaticValue: 100, IsStatic: true},
		MinRowCount:                   tools.Resolvable[*ctxform.FormSubmit[T], int]{StaticValue: 0, IsStatic: true},
	}
	tools.SetFieldValue(&kv.KeyLabelStr, func(ctx *ctxform.Field[T]) string { return i18n.T(ctx, "ui.key_value.key") })
	tools.SetFieldValue(&kv.ValueLabelStr, func(ctx *ctxform.Field[T]) string { return i18n.T(ctx, "ui.key_value.value") })
	tools.SetFieldValue(&kv.AddLabelStr, func(ctx *ctxform.Field[T]) string { return i18n.T(ctx, "ui.key_value.add_row") })

	// The front-end sends add / delete / reorder through the live cycle, as a
	// repeater's does.
	tools.SetFieldValue(&kv.LiveBool, true)

	node := kv.FieldNode()
	node.SetDataShaping()
	node.SetRelationships(rowRelationships)

	// The column headers name the inputs; each input keeps its label for
	// assistive technology and its messages, and the view hides it.
	kv.keyField = fields.NewInput[T](keyValueKeyName).
		LabelFn(func(ctx *ctxform.Field[T]) (string, error) { return kv.KeyLabelStr.Get(ctx), nil }).
		Required().
		HideRequired()
	kv.valueField = fields.NewInput[T](keyValueValueName).
		LabelFn(func(ctx *ctxform.Field[T]) (string, error) { return kv.ValueLabelStr.Get(ctx), nil })
	kv.setRows()
	return kv
}

// Label sets the field's label, shown above the rows. An empty label removes it.
func (kv *KeyValueResolvable[T]) Label(value string) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.LabelStr, value)
	return kv
}

// LabelFn is the per-request variant of Label.
func (kv *KeyValueResolvable[T]) LabelFn(value func(ctx *ctxform.Field[T]) (string, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.LabelStr, value)
	return kv
}

// KeyLabel sets the heading of the key column ("Key" by default).
func (kv *KeyValueResolvable[T]) KeyLabel(value string) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.KeyLabelStr, value)
	return kv
}

// KeyLabelFn is the per-request variant of KeyLabel.
func (kv *KeyValueResolvable[T]) KeyLabelFn(value func(ctx *ctxform.Field[T]) (string, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.KeyLabelStr, value)
	return kv
}

// ValueLabel sets the heading of the value column ("Value" by default).
func (kv *KeyValueResolvable[T]) ValueLabel(value string) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.ValueLabelStr, value)
	return kv
}

// ValueLabelFn is the per-request variant of ValueLabel.
func (kv *KeyValueResolvable[T]) ValueLabelFn(value func(ctx *ctxform.Field[T]) (string, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.ValueLabelStr, value)
	return kv
}

// KeyPlaceholder sets the placeholder of every row's key input.
func (kv *KeyValueResolvable[T]) KeyPlaceholder(value string) *KeyValueResolvable[T] {
	kv.keyField.Placeholder(value)
	return kv
}

// KeyPlaceholderFn is the per-request variant of KeyPlaceholder.
func (kv *KeyValueResolvable[T]) KeyPlaceholderFn(value func(ctx *ctxform.Field[T]) (string, error)) *KeyValueResolvable[T] {
	kv.keyField.PlaceholderFn(value)
	return kv
}

// ValuePlaceholder sets the placeholder of every row's value input.
func (kv *KeyValueResolvable[T]) ValuePlaceholder(value string) *KeyValueResolvable[T] {
	kv.valueField.Placeholder(value)
	return kv
}

// ValuePlaceholderFn is the per-request variant of ValuePlaceholder.
func (kv *KeyValueResolvable[T]) ValuePlaceholderFn(value func(ctx *ctxform.Field[T]) (string, error)) *KeyValueResolvable[T] {
	kv.valueField.PlaceholderFn(value)
	return kv
}

// KeyRules adds rules every key must pass, on top of being present and unused
// by an earlier row.
func (kv *KeyValueResolvable[T]) KeyRules(fns ...*rules.Rule) *KeyValueResolvable[T] {
	kv.keyField.Rules(fns...)
	return kv
}

// ValueRules adds rules every value must pass. A value may be empty unless a
// rule here (rules.Required()) says otherwise.
func (kv *KeyValueResolvable[T]) ValueRules(fns ...*rules.Rule) *KeyValueResolvable[T] {
	kv.valueField.Rules(fns...)
	return kv
}

// AddLabel sets the text of the button that adds a row ("Add row" by default).
func (kv *KeyValueResolvable[T]) AddLabel(value string) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.AddLabelStr, value)
	return kv
}

// AddLabelFn is the per-request variant of AddLabel.
func (kv *KeyValueResolvable[T]) AddLabelFn(value func(ctx *ctxform.Field[T]) (string, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.AddLabelStr, value)
	return kv
}

// Deletable shows a delete button on each row, as rows have by default.
// Deletable(false) removes it, and the server refuses to delete a row: a row
// the user adds then stays until the form is reloaded, and needs a key before
// the form saves.
func (kv *KeyValueResolvable[T]) Deletable(on ...bool) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.DeletableBool, len(on) == 0 || on[0])
	return kv
}

// DeletableFn is the per-request variant of Deletable.
func (kv *KeyValueResolvable[T]) DeletableFn(deletable func(ctx *ctxform.Field[T]) (bool, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.DeletableBool, deletable)
	return kv
}

// Reorderable shows a drag handle on each row and lets the user reorder the
// rows; the model's slice takes their new order. Rows can't be reordered by
// default.
func (kv *KeyValueResolvable[T]) Reorderable(on ...bool) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.ReorderableBool, len(on) == 0 || on[0])
	return kv
}

// ReorderableFn is the per-request variant of Reorderable.
func (kv *KeyValueResolvable[T]) ReorderableFn(reorderable func(ctx *ctxform.Field[T]) (bool, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.ReorderableBool, reorderable)
	return kv
}

// ValidationMessages words the validation messages of every row's key and value inputs itself, by the catalogue key
// of the message each replaces, as InputResolvable.ValidationMessages does: "validation.duplicate_key" for a key an
// earlier row already uses, "validation.required" for a missing key, and so on. Calling it again replaces the map.
func (kv *KeyValueResolvable[T]) ValidationMessages(messages map[string]string) *KeyValueResolvable[T] {
	kv.keyField.ValidationMessages(messages)
	kv.valueField.ValidationMessages(messages)
	return kv
}

// ValidationMessagesFn is the per-request variant of ValidationMessages. It runs with the context of the row input
// whose rules need a message, and its messages are used as they are.
func (kv *KeyValueResolvable[T]) ValidationMessagesFn(messages func(ctx *ctxform.Field[T]) (map[string]string, error)) *KeyValueResolvable[T] {
	kv.keyField.ValidationMessagesFn(messages)
	kv.valueField.ValidationMessagesFn(messages)
	return kv
}

// MaxCount caps the number of rows (100 by default). Once reached, the add
// button is hidden and the server refuses to add a row. 0 allows none;
// NoMaxCount lifts the cap.
func (kv *KeyValueResolvable[T]) MaxCount(count int) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.MaxRowCount, count)
	return kv
}

// MaxCountFn is the per-request variant of MaxCount.
func (kv *KeyValueResolvable[T]) MaxCountFn(count func(ctx *ctxform.FormSubmit[T]) (int, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.MaxRowCount, count)
	return kv
}

// MinCount sets the number of rows always shown and stops the user from
// deleting below it. Every row needs a key, so it also requires at least count
// pairs: an empty row shown to make up the count refuses the save.
func (kv *KeyValueResolvable[T]) MinCount(count int) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.MinRowCount, count)
	return kv
}

// MinCountFn is the per-request variant of MinCount.
func (kv *KeyValueResolvable[T]) MinCountFn(count func(ctx *ctxform.FormSubmit[T]) (int, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&kv.MinRowCount, count)
	return kv
}

func (kv *KeyValueResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	copied := &KeyValueResolvable[T]{
		BaseFormFieldLayoutResolvable: kv.BaseFormFieldLayoutResolvable.Copy(),
		KeyLabelStr:                   kv.KeyLabelStr,
		ValueLabelStr:                 kv.ValueLabelStr,
		AddLabelStr:                   kv.AddLabelStr,
		DeletableBool:                 kv.DeletableBool,
		ReorderableBool:               kv.ReorderableBool,
		MaxRowCount:                   kv.MaxRowCount,
		MinRowCount:                   kv.MinRowCount,
		keyField:                      kv.keyField.Copy().(*fields.InputResolvable[T]),
		valueField:                    kv.valueField.Copy().(*fields.InputResolvable[T]),
	}
	// Bind row generation to the request-scoped copy, as a repeater's Copy does.
	copied.setRows()
	return copied
}

func (kv *KeyValueResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return registry.MustResolveConcreteWithContext[*KeyValueResolvable[T], *KeyValueConcrete, *ctxform.Field[T]](
		ctx, resolvers.KeyValueResolver, kv,
	)
}

// setRows wires the row inputs under the field and stamps out one row per
// item, as a repeater's Schema does.
func (kv *KeyValueResolvable[T]) setRows() {
	fields := []field.IFormFieldResolvable[T]{kv.keyField, kv.valueField}
	nodes := make([]*field.FieldNode, len(fields))
	for i, f := range fields {
		nodes[i] = f.FieldNode()
		kv.Actionable.SubActionable(nodes[i].Actionable())
	}
	kv.FieldNode().SetChildren(nodes)

	tools.SetFieldValue(&kv.SchemaArr, func(ctx *ctxform.FormSubmit[T]) []field.IFormFieldResolvable[T] {
		count := repeaterStateCount(ctx, kv.Name, kv.MinRowCount.Get(ctx), kv.MaxRowCount.Get(ctx))
		itemIDs := repeaterItemIDs(ctx, kv.Name, count)
		rows := make([]field.IFormFieldResolvable[T], 0, count)
		for i := range count {
			rows = append(rows, kv.buildRow(i, itemIDs[i]))
		}
		return rows
	})
	kv.SetSchemaMap()
}

// buildRow copies the key and value inputs into the row at index i. The key
// input also refuses a key an earlier row uses.
func (kv *KeyValueResolvable[T]) buildRow(i int, itemID string) *RepeaterCardResolvable[T] {
	key := kv.keyField.Copy().(*fields.InputResolvable[T])
	key.ValidateFn(distinctKey[T](kv.Name, i))
	fields := []field.IFormFieldResolvable[T]{key, kv.valueField.Copy()}
	for j, f := range fields {
		for _, mutate := range kv.SchemaArrResolutionMutations {
			f = mutate(f)
		}
		fields[j] = f
	}

	row := newRow[T](kv.FieldNode(), kv.Name, i, itemID)
	row.Schema(fields...)
	return row
}

// distinctKey refuses the key of the row at index when an earlier row of the
// field at path uses it, or one that looks the same.
func distinctKey[T core.Model](path string, index int) rules.CustomValidationCallback[T] {
	return func(ctx *ctxform.Field[T]) error {
		state := ctx.State()
		own := stateKey(state, path, index)
		if own == "" {
			return nil
		}
		for earlier := range index {
			if stateKey(state, path, earlier) == own {
				return rules.NewValidationError(rules.Message(ctx, "validation.duplicate_key"))
			}
		}
		return nil
	}
}

// stateKey returns the key of the row at index as keys are compared: without
// the space around it and characters that don't show, such as a zero-width
// space, and with each accented letter in one form, whether it was typed as one
// character or as a letter and its accent.
func stateKey(state formstate.View, path string, index int) string {
	value, ok := state.Get(fmt.Sprintf("%s[%d].%s", path, index, keyValueKeyName))
	if !ok {
		return ""
	}
	values := value.Values()
	if len(values) == 0 {
		return ""
	}
	shown := strings.Map(func(char rune) rune {
		if unicode.Is(unicode.Cf, char) {
			return -1
		}
		return char
	}, values[0])
	return norm.NFC.String(strings.TrimSpace(shown))
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// ColumnSpanFixed allows you to set a fixed column span for your layout, as a field's ColumnSpanFixed does. This is for
// the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the
// SchemaColumns methods.
func (rg *KeyValueResolvable[T]) ColumnSpanFixed(columns int) *KeyValueResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, fieldutil.ColumnSpanFixed(columns))
	return rg
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (rg *KeyValueResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return rg
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// This is for the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (rg *KeyValueResolvable[T]) ColumnSpan(spans map[string]int) *KeyValueResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (rg *KeyValueResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFull allows you to set a full column span for your layout. This is for the grid/form that contains your layout.
// For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
func (rg *KeyValueResolvable[T]) ColumnSpanFull(on ...bool) *KeyValueResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&rg.ColumnSpanMap, map[string]int(nil))
		return rg
	}
	tools.SetFieldValue(&rg.ColumnSpanMap, map[string]int{})
	return rg
}

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the layout spans the whole grid when it returns true, and
// one column otherwise.
func (rg *KeyValueResolvable[T]) ColumnSpanFullFn(full func(ctx *ctxform.Field[T]) (bool, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, fieldutil.ColumnSpanFullWhen(full))
	return rg
}

// Attributes adds custom HTML attributes to the layout's outer element (a tab's
// button, a wizard step's section). A class joins the element's own classes. A
// grid or fieldset keeps an x-data given here; a layout with an Alpine
// component of its own (a card, a repeater, tabs, a wizard) drops it, and
// asserts.
func (rg *KeyValueResolvable[T]) Attributes(attributes templ.Attributes) *KeyValueResolvable[T] {
	tools.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// AttributesFn is a callback wrapper for Attributes
func (rg *KeyValueResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *KeyValueResolvable[T]) Hidden(on ...bool) *KeyValueResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) == 0 || on[0])
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *KeyValueResolvable[T]) HiddenFn(value func(ctx *ctxform.Field[T]) (bool, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the layout visible. By default, all layouts are visible. See Hidden for the inverse.
func (ir *KeyValueResolvable[T]) Visible(on ...bool) *KeyValueResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) > 0 && !on[0])
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *KeyValueResolvable[T]) VisibleFn(value func(ctx *ctxform.Field[T]) (bool, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, tools.NotFn(value))
	return ir
}

// Disabled disables this layout. When a layout is disabled, every form
// component nested underneath it is disabled too (they can not be interacted
// with and are not submitted with the form).
func (ir *KeyValueResolvable[T]) Disabled(on ...bool) *KeyValueResolvable[T] {
	tools.SetFieldValue(&ir.DisabledBool, len(on) == 0 || on[0])
	return ir
}

// DisabledFn is a callback wrapper for Disabled, resolving the disabled state
// per request. When it resolves true, all descendant components are disabled.
func (ir *KeyValueResolvable[T]) DisabledFn(value func(ctx *ctxform.Field[T]) (bool, error)) *KeyValueResolvable[T] {
	tools.SetFieldValue(&ir.DisabledBool, value)
	return ir
}

// END GENERATED METHODS
