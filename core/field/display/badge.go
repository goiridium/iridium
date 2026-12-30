package display

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium-icons/icon"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/internal/format"
	"github.com/goiridium/iridium/core/table/column/columns/config"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

// BadgeVariant is a badge's built-in style, the same as a badge column's.
type BadgeVariant = config.BadgeVariant

// The built-in badge styles.
const (
	BadgePrimary     = config.BadgePrimary
	BadgeSecondary   = config.BadgeSecondary
	BadgeDestructive = config.BadgeDestructive
	BadgeOutline     = config.BadgeOutline
	BadgeSuccess     = config.BadgeSuccess
	BadgeWarning     = config.BadgeWarning
	BadgeInfo        = config.BadgeInfo
)

// BadgeResolvable shows each of a record's values as a badge, styled like a
// badge column's. The variant, colour and icon can follow the value, so a
// status reads at a glance.
type BadgeResolvable[T core.Model] struct {
	base[T]
	variant   tools.Resolvable[*ctxform.Field[T], BadgeVariant]
	variantFn func(value string, ctx *ctxform.Field[T]) (BadgeVariant, error)
	color     func(value string, ctx *ctxform.Field[T]) (string, error)
	icon      func(value string, ctx *ctxform.Field[T]) (*icon.Icon, error)
}

// NewBadge returns a display field showing the model's field name
// as badges.
func NewBadge[T core.Model](name string) *BadgeResolvable[T] {
	return &BadgeResolvable[T]{base: newBase[T](name)}
}

// Resolve resolves the field; its badges are rendered through the
// DisplayBadge view.
func (d *BadgeResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return d.resolve(ctx, func(f Field, ctx *ctxform.Field[T]) (templ.Component, error) {
		concrete := &BadgeConcrete{Field: f, Badges: make([]Badge, 0, len(f.Values))}
		for _, value := range f.Values {
			variant := d.variant.Get(ctx)
			if d.variantFn != nil {
				picked, err := valueFn(ctx, "VariantFn", d.variantFn, value.Raw)
				if err != nil {
					return nil, err
				}
				variant = picked
			}
			if variant == "" {
				variant = BadgePrimary
			}
			badge := Badge{Text: value.Text, ClassStr: string(variant)}
			if d.color != nil {
				color, err := valueFn(ctx, "ColorFn", d.color, value.Raw)
				if err != nil {
					return nil, err
				}
				badge.StyleStr = format.BadgeStyle(color)
			}
			if d.icon != nil {
				badgeIcon, err := valueFn(ctx, "IconFn", d.icon, value.Raw)
				if err != nil {
					return nil, err
				}
				badge.IconObj = badgeIcon
			}
			concrete.Badges = append(concrete.Badges, badge)
		}
		return concrete.Component(), nil
	})
}

// Options shows the label of the option whose key is the value, for a field
// that stores a key: the options its select offers. A value that isn't among
// them is shown as it is. VariantFn, ColorFn and IconFn still get the stored
// value, FormatFn's text wins over a label, and a StateFn's answer is looked
// up too.
func (d *BadgeResolvable[T]) Options(options []collections.Pair[string, string]) *BadgeResolvable[T] {
	d.setOptions(options)
	return d
}

// OptionsFn is the callback variant of Options.
func (d *BadgeResolvable[T]) OptionsFn(options func(ctx *ctxform.Field[T]) ([]collections.Pair[string, string], error)) *BadgeResolvable[T] {
	d.setOptionsFn(options)
	return d
}

// Variant sets every badge's built-in style (BadgePrimary without one).
func (d *BadgeResolvable[T]) Variant(variant BadgeVariant) *BadgeResolvable[T] {
	tools.SetFieldValue(&d.variant, variant)
	d.variantFn = nil
	return d
}

// VariantFn picks each badge's built-in style from its value, such as
// BadgeDestructive for "overdue".
func (d *BadgeResolvable[T]) VariantFn(variant func(value string, ctx *ctxform.Field[T]) (BadgeVariant, error)) *BadgeResolvable[T] {
	d.variantFn = variant
	return d
}

// Color paints every badge a colour ("#16a34a") or gives it CSS
// declarations ("background: #16a34a; color: white"). A hex background
// without a text colour gets black or white text, whichever reads better.
func (d *BadgeResolvable[T]) Color(color string) *BadgeResolvable[T] {
	d.color = func(string, *ctxform.Field[T]) (string, error) { return color, nil }
	return d
}

// ColorFn picks each badge's colour from its value; an empty colour keeps
// the badge's variant.
func (d *BadgeResolvable[T]) ColorFn(color func(value string, ctx *ctxform.Field[T]) (string, error)) *BadgeResolvable[T] {
	d.color = color
	return d
}

// Icon shows an icon before every badge's text.
func (d *BadgeResolvable[T]) Icon(i *icon.Icon) *BadgeResolvable[T] {
	d.icon = func(string, *ctxform.Field[T]) (*icon.Icon, error) { return i, nil }
	return d
}

// IconFn picks each badge's icon from its value; nil shows none.
func (d *BadgeResolvable[T]) IconFn(i func(value string, ctx *ctxform.Field[T]) (*icon.Icon, error)) *BadgeResolvable[T] {
	d.icon = i
	return d
}

// BadgeConcrete is a resolved badge display field, as its view renders it.
type BadgeConcrete struct {
	Field
	Badges []Badge
}

// Badge is one badge as shown.
type Badge struct {
	Text     string
	ClassStr string
	StyleStr string
	IconObj  *icon.Icon
}

// Component renders the field's registered view.
func (b *BadgeConcrete) Component() templ.Component {
	if b.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveTypedView(viewname.DisplayBadge, b)
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// FieldNode returns the field's name and its place in its form.
func (d *BadgeResolvable[T]) FieldNode() *field.FieldNode {
	return d.custom.FieldNode()
}

// Copy returns an independent copy of the field.
func (d *BadgeResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	c := *d
	c.base = d.base.copy()
	return &c
}

// Label sets the field's label. Without one, the label is the field's name in
// words: "First name" for FirstName.
func (d *BadgeResolvable[T]) Label(label string) *BadgeResolvable[T] {
	d.custom.Label(label)
	return d
}

// LabelFn is the callback variant of Label.
func (d *BadgeResolvable[T]) LabelFn(label func(ctx *ctxform.Field[T]) (string, error)) *BadgeResolvable[T] {
	d.custom.LabelFn(label)
	return d
}

// Tooltip sets the tooltip beside the field's label.
func (d *BadgeResolvable[T]) Tooltip(tip string) *BadgeResolvable[T] {
	d.custom.Tooltip(tip)
	return d
}

// TooltipFn is the callback variant of Tooltip.
func (d *BadgeResolvable[T]) TooltipFn(tip func(ctx *ctxform.Field[T]) (string, error)) *BadgeResolvable[T] {
	d.custom.TooltipFn(tip)
	return d
}

// Description sets the muted text beside the field's label.
func (d *BadgeResolvable[T]) Description(description string) *BadgeResolvable[T] {
	d.custom.Description(description)
	return d
}

// DescriptionFn is the callback variant of Description.
func (d *BadgeResolvable[T]) DescriptionFn(description func(ctx *ctxform.Field[T]) (string, error)) *BadgeResolvable[T] {
	d.custom.DescriptionFn(description)
	return d
}

// Inline puts the label beside the value instead of above it.
func (d *BadgeResolvable[T]) Inline(on ...bool) *BadgeResolvable[T] {
	d.custom.Inline(on...)
	return d
}

// InlineFn is the callback variant of Inline.
func (d *BadgeResolvable[T]) InlineFn(inline func(ctx *ctxform.Field[T]) (bool, error)) *BadgeResolvable[T] {
	d.custom.InlineFn(inline)
	return d
}

// Hidden hides the field. See Visible for the inverse.
func (d *BadgeResolvable[T]) Hidden(on ...bool) *BadgeResolvable[T] {
	d.custom.Hidden(on...)
	return d
}

// HiddenFn is the callback variant of Hidden.
func (d *BadgeResolvable[T]) HiddenFn(hidden func(ctx *ctxform.Field[T]) (bool, error)) *BadgeResolvable[T] {
	d.custom.HiddenFn(hidden)
	return d
}

// Visible shows the field; fields are visible by default. See Hidden.
func (d *BadgeResolvable[T]) Visible(on ...bool) *BadgeResolvable[T] {
	d.custom.Visible(on...)
	return d
}

// VisibleFn is the callback variant of Visible.
func (d *BadgeResolvable[T]) VisibleFn(visible func(ctx *ctxform.Field[T]) (bool, error)) *BadgeResolvable[T] {
	d.custom.VisibleFn(visible)
	return d
}

// ColumnSpan sets the field's column span per screen size (Tailwind
// breakpoints). Example: ColumnSpan(map[string]int{"xs": 2, "md": 4})
func (d *BadgeResolvable[T]) ColumnSpan(spans map[string]int) *BadgeResolvable[T] {
	d.custom.ColumnSpan(spans)
	return d
}

// ColumnSpanFn is the callback variant of ColumnSpan.
func (d *BadgeResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *BadgeResolvable[T] {
	d.custom.ColumnSpanFn(spans)
	return d
}

// ColumnSpanFixed sets one column span for every screen size.
func (d *BadgeResolvable[T]) ColumnSpanFixed(spans int) *BadgeResolvable[T] {
	d.custom.ColumnSpanFixed(spans)
	return d
}

// ColumnSpanFull spans the whole grid the field is in.
func (d *BadgeResolvable[T]) ColumnSpanFull(on ...bool) *BadgeResolvable[T] {
	d.custom.ColumnSpanFull(on...)
	return d
}

// Attributes sets attributes on the element holding the field's value.
func (d *BadgeResolvable[T]) Attributes(attributes templ.Attributes) *BadgeResolvable[T] {
	d.custom.Attributes(attributes)
	return d
}

// AttributesFn is the callback variant of Attributes.
func (d *BadgeResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *BadgeResolvable[T] {
	d.custom.AttributesFn(attributes)
	return d
}

// StateFn sets the value the field shows in place of the record's: a computed
// or related value. It runs when the field renders, not while a form saves.
func (d *BadgeResolvable[T]) StateFn(state func(ctx *ctxform.Field[T]) (string, error)) *BadgeResolvable[T] {
	d.state = tools.MapFn(state, func(value string) []string { return []string{value} })
	d.stateSetter = "StateFn"
	return d
}

// StateArrFn is StateFn for several values, each shown on its own.
func (d *BadgeResolvable[T]) StateArrFn(state func(ctx *ctxform.Field[T]) ([]string, error)) *BadgeResolvable[T] {
	d.state = state
	d.stateSetter = "StateArrFn"
	return d
}

// FormatFn turns each value into the text shown for it, such as a status
// code into its name. Styles chosen from the value (a badge's variant, an
// icon) still see the value itself.
func (d *BadgeResolvable[T]) FormatFn(format func(value string, ctx *ctxform.Field[T]) (string, error)) *BadgeResolvable[T] {
	d.format = format
	return d
}

// Placeholder is the muted text shown when the field has no value. Without
// one, an empty field shows nothing under its label.
func (d *BadgeResolvable[T]) Placeholder(text string) *BadgeResolvable[T] {
	tools.SetFieldValue(&d.placeholder, text)
	return d
}

// PlaceholderFn is the callback variant of Placeholder.
func (d *BadgeResolvable[T]) PlaceholderFn(text func(ctx *ctxform.Field[T]) (string, error)) *BadgeResolvable[T] {
	tools.SetFieldValue(&d.placeholder, text)
	return d
}

// Copyable lets the reader click a value to copy it to the clipboard.
func (d *BadgeResolvable[T]) Copyable(on ...bool) *BadgeResolvable[T] {
	tools.SetFieldValue(&d.copyable, len(on) == 0 || on[0])
	return d
}

// CopyableFn is the callback variant of Copyable.
func (d *BadgeResolvable[T]) CopyableFn(copyable func(ctx *ctxform.Field[T]) (bool, error)) *BadgeResolvable[T] {
	tools.SetFieldValue(&d.copyable, copyable)
	return d
}

// END GENERATED METHODS
