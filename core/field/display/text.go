package display

import (
	stdcontext "context"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/internal/format"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
)

// Default layouts of Date and DateTime.
const (
	DateLayout     = "2 Jan 2006"
	DateTimeLayout = "2 Jan 2006, 15:04"
)

// TextResolvable shows a record's value as text. Several values (a slice
// field, or StateArr) are shown one per line, or as a bulleted list.
type TextResolvable[T core.Model] struct {
	base[T]
	numeric  tools.Resolvable[*ctxform.Field[T], bool]
	money    tools.Resolvable[*ctxform.Field[T], string]
	date     tools.Resolvable[*ctxform.Field[T], string]
	dateOnly bool
	limit    tools.Resolvable[*ctxform.Field[T], int]
	prefix   tools.Resolvable[*ctxform.Field[T], string]
	suffix   tools.Resolvable[*ctxform.Field[T], string]
	bulleted tools.Resolvable[*ctxform.Field[T], bool]
	url      func(value string, ctx *ctxform.Field[T]) (string, error)
	newTab   bool
}

// NewText returns a display field showing the model's field name
// as text.
func NewText[T core.Model](name string) *TextResolvable[T] {
	return &TextResolvable[T]{base: newBase[T](name)}
}

// Resolve resolves the field; its text is rendered through the DisplayText
// view.
func (d *TextResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	return d.resolve(ctx, func(f Field, ctx *ctxform.Field[T]) (templ.Component, error) {
		concrete := &TextConcrete{
			Field:        f,
			NumericBool:  d.numeric.Get(ctx),
			CurrencyStr:  d.money.Get(ctx),
			DateLayout:   d.date.Get(ctx),
			DateOnlyBool: d.dateOnly,
			LimitInt:     d.limit.Get(ctx),
			PrefixStr:    d.prefix.Get(ctx),
			SuffixStr:    d.suffix.Get(ctx),
			BulletedBool: d.bulleted.Get(ctx),
			NewTabBool:   d.newTab,
		}
		if d.url != nil {
			concrete.URLs = make([]string, len(f.Values))
			for i, value := range f.Values {
				url, err := valueFn(ctx, "URLFn", d.url, value.Raw)
				if err != nil {
					return nil, err
				}
				concrete.URLs[i] = url
			}
		}
		return concrete.Component(), nil
	})
}

// Options shows the label of the option whose key is the value, for a field
// that stores a key: the options its select offers. A value that isn't among
// them is shown as it is. URLFn still gets the stored value, FormatFn's text
// wins over a label, and a StateFn's answer is looked up too.
func (d *TextResolvable[T]) Options(options []collections.Pair[string, string]) *TextResolvable[T] {
	d.setOptions(options)
	return d
}

// OptionsFn is the callback variant of Options.
func (d *TextResolvable[T]) OptionsFn(options func(ctx *ctxform.Field[T]) ([]collections.Pair[string, string], error)) *TextResolvable[T] {
	d.setOptionsFn(options)
	return d
}

// Numeric groups a plain decimal value with the reader's locale separators
// (1234567.5 shows as 1,234,567.5 in English), as a numeric text column does.
func (d *TextResolvable[T]) Numeric(on ...bool) *TextResolvable[T] {
	tools.SetFieldValue(&d.numeric, len(on) == 0 || on[0])
	return d
}

// NumericFn is the callback variant of Numeric.
func (d *TextResolvable[T]) NumericFn(numeric func(ctx *ctxform.Field[T]) (bool, error)) *TextResolvable[T] {
	tools.SetFieldValue(&d.numeric, numeric)
	return d
}

// Money shows a numeric value as an amount of currency, an ISO 4217 code
// such as "USD" or "EUR", in the reader's locale. A value that isn't a
// number is shown as it is.
func (d *TextResolvable[T]) Money(currency string) *TextResolvable[T] {
	tools.SetFieldValue(&d.money, currency)
	return d
}

// MoneyFn is the callback variant of Money.
func (d *TextResolvable[T]) MoneyFn(currency func(ctx *ctxform.Field[T]) (string, error)) *TextResolvable[T] {
	tools.SetFieldValue(&d.money, currency)
	return d
}

// Date shows a time value as a date with Go's time layout (DateLayout,
// "2 Jan 2006", without one). A date stored without a time (at midnight UTC,
// as a date field stores it) shows as that date; any other time shows its
// date in the app's time zone. A value that isn't a time is shown as it is.
// Month and day names are English; use State to show them in the reader's
// language.
func (d *TextResolvable[T]) Date(layout ...string) *TextResolvable[T] {
	tools.SetFieldValue(&d.date, firstOr(layout, DateLayout))
	d.dateOnly = true
	return d
}

// DateTime shows a time value as its date and time of day in the app's time
// zone (DateTimeLayout, "2 Jan 2006, 15:04", without a layout).
func (d *TextResolvable[T]) DateTime(layout ...string) *TextResolvable[T] {
	tools.SetFieldValue(&d.date, firstOr(layout, DateTimeLayout))
	d.dateOnly = false
	return d
}

// Limit cuts each value to at most characters characters, ending it with an
// ellipsis; the full text is in its title.
func (d *TextResolvable[T]) Limit(characters int) *TextResolvable[T] {
	tools.SetFieldValue(&d.limit, characters)
	return d
}

// Prefix is text shown before each value, such as a unit.
func (d *TextResolvable[T]) Prefix(text string) *TextResolvable[T] {
	tools.SetFieldValue(&d.prefix, text)
	return d
}

// Suffix is text shown after each value, such as a unit.
func (d *TextResolvable[T]) Suffix(text string) *TextResolvable[T] {
	tools.SetFieldValue(&d.suffix, text)
	return d
}

// Bulleted shows several values as a bulleted list instead of one per line.
func (d *TextResolvable[T]) Bulleted(on ...bool) *TextResolvable[T] {
	tools.SetFieldValue(&d.bulleted, len(on) == 0 || on[0])
	return d
}

// URLFn links each value to the address fn returns for it; an empty address
// leaves that value unlinked. Unsafe schemes such as javascript: are refused.
func (d *TextResolvable[T]) URLFn(fn func(value string, ctx *ctxform.Field[T]) (string, error)) *TextResolvable[T] {
	d.url = fn
	return d
}

// OpenURLInNewTab opens the field's links in a new tab.
func (d *TextResolvable[T]) OpenURLInNewTab(on ...bool) *TextResolvable[T] {
	d.newTab = len(on) == 0 || on[0]
	return d
}

func firstOr(values []string, fallback string) string {
	if len(values) > 0 && values[0] != "" {
		return values[0]
	}
	return fallback
}

// TextConcrete is a resolved text display field, as its view renders it.
type TextConcrete struct {
	Field
	NumericBool  bool
	CurrencyStr  string
	DateLayout   string
	DateOnlyBool bool
	LimitInt     int
	PrefixStr    string
	SuffixStr    string
	BulletedBool bool
	NewTabBool   bool
	// URLs holds each value's link, or is nil when the field links nothing.
	URLs []string
}

// Component renders the field's registered view.
func (t *TextConcrete) Component() templ.Component {
	if t.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveTypedView(views.DisplayText, t)
}

// TextItem is one value of a text display field as shown.
type TextItem struct {
	// Text is what the reader sees; Full is the whole text when Limit cut it.
	Text string
	Full string
	URL  string
	// Copy is the value copied when the field is copyable.
	Copy string
}

// Items returns the field's values as shown, formatted for the request's
// locale.
func (t *TextConcrete) Items(ctx stdcontext.Context) []TextItem {
	items := make([]TextItem, 0, len(t.Values))
	locale := i18n.Locale(ctx)
	for i, value := range t.Values {
		text := value.Text
		switch {
		case t.DateLayout != "" && t.DateOnlyBool:
			text = format.Date(text, t.DateLayout, config.From(ctx).GetLocation())
		case t.DateLayout != "":
			text = format.Time(text, t.DateLayout, config.From(ctx).GetLocation())
		case t.CurrencyStr != "":
			text = format.Money(text, t.CurrencyStr, locale)
		case t.NumericBool:
			text = format.Number(text, locale)
		}
		text = format.Affix(t.PrefixStr, text, t.SuffixStr)
		item := TextItem{Text: text, Copy: text}
		if t.LimitInt > 0 {
			if cut, ok := format.Limit(text, t.LimitInt); ok {
				item.Text, item.Full = cut, text
			}
		}
		if i < len(t.URLs) {
			item.URL = t.URLs[i]
		}
		items = append(items, item)
	}
	return items
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// FieldNode returns the field's name and its place in its form.
func (d *TextResolvable[T]) FieldNode() *field.FieldNode {
	return d.custom.FieldNode()
}

// Copy returns an independent copy of the field.
func (d *TextResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	c := *d
	c.base = d.base.copy()
	return &c
}

// Label sets the field's label. Without one, the label is the field's name in
// words: "First name" for FirstName.
func (d *TextResolvable[T]) Label(label string) *TextResolvable[T] {
	d.custom.Label(label)
	return d
}

// LabelFn is the callback variant of Label.
func (d *TextResolvable[T]) LabelFn(label func(ctx *ctxform.Field[T]) (string, error)) *TextResolvable[T] {
	d.custom.LabelFn(label)
	return d
}

// Tooltip sets the tooltip beside the field's label.
func (d *TextResolvable[T]) Tooltip(tip string) *TextResolvable[T] {
	d.custom.Tooltip(tip)
	return d
}

// TooltipFn is the callback variant of Tooltip.
func (d *TextResolvable[T]) TooltipFn(tip func(ctx *ctxform.Field[T]) (string, error)) *TextResolvable[T] {
	d.custom.TooltipFn(tip)
	return d
}

// Description sets the muted text beside the field's label.
func (d *TextResolvable[T]) Description(description string) *TextResolvable[T] {
	d.custom.Description(description)
	return d
}

// DescriptionFn is the callback variant of Description.
func (d *TextResolvable[T]) DescriptionFn(description func(ctx *ctxform.Field[T]) (string, error)) *TextResolvable[T] {
	d.custom.DescriptionFn(description)
	return d
}

// Inline puts the label beside the value instead of above it.
func (d *TextResolvable[T]) Inline(on ...bool) *TextResolvable[T] {
	d.custom.Inline(on...)
	return d
}

// InlineFn is the callback variant of Inline.
func (d *TextResolvable[T]) InlineFn(inline func(ctx *ctxform.Field[T]) (bool, error)) *TextResolvable[T] {
	d.custom.InlineFn(inline)
	return d
}

// Hidden hides the field. See Visible for the inverse.
func (d *TextResolvable[T]) Hidden(on ...bool) *TextResolvable[T] {
	d.custom.Hidden(on...)
	return d
}

// HiddenFn is the callback variant of Hidden.
func (d *TextResolvable[T]) HiddenFn(hidden func(ctx *ctxform.Field[T]) (bool, error)) *TextResolvable[T] {
	d.custom.HiddenFn(hidden)
	return d
}

// Visible shows the field; fields are visible by default. See Hidden.
func (d *TextResolvable[T]) Visible(on ...bool) *TextResolvable[T] {
	d.custom.Visible(on...)
	return d
}

// VisibleFn is the callback variant of Visible.
func (d *TextResolvable[T]) VisibleFn(visible func(ctx *ctxform.Field[T]) (bool, error)) *TextResolvable[T] {
	d.custom.VisibleFn(visible)
	return d
}

// ColumnSpan sets the field's column span per screen size (Tailwind
// breakpoints). Example: ColumnSpan(map[string]int{"xs": 2, "md": 4})
func (d *TextResolvable[T]) ColumnSpan(spans map[string]int) *TextResolvable[T] {
	d.custom.ColumnSpan(spans)
	return d
}

// ColumnSpanFn is the callback variant of ColumnSpan.
func (d *TextResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *TextResolvable[T] {
	d.custom.ColumnSpanFn(spans)
	return d
}

// ColumnSpanFixed sets one column span for every screen size.
func (d *TextResolvable[T]) ColumnSpanFixed(spans int) *TextResolvable[T] {
	d.custom.ColumnSpanFixed(spans)
	return d
}

// ColumnSpanFull spans the whole grid the field is in.
func (d *TextResolvable[T]) ColumnSpanFull(on ...bool) *TextResolvable[T] {
	d.custom.ColumnSpanFull(on...)
	return d
}

// Attributes sets attributes on the element holding the field's value.
func (d *TextResolvable[T]) Attributes(attributes templ.Attributes) *TextResolvable[T] {
	d.custom.Attributes(attributes)
	return d
}

// AttributesFn is the callback variant of Attributes.
func (d *TextResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *TextResolvable[T] {
	d.custom.AttributesFn(attributes)
	return d
}

// StateFn sets the value the field shows in place of the record's: a computed
// or related value. It runs when the field renders, not while a form saves.
func (d *TextResolvable[T]) StateFn(state func(ctx *ctxform.Field[T]) (string, error)) *TextResolvable[T] {
	d.state = tools.MapFn(state, func(value string) []string { return []string{value} })
	d.stateSetter = "StateFn"
	return d
}

// StateArrFn is StateFn for several values, each shown on its own.
func (d *TextResolvable[T]) StateArrFn(state func(ctx *ctxform.Field[T]) ([]string, error)) *TextResolvable[T] {
	d.state = state
	d.stateSetter = "StateArrFn"
	return d
}

// FormatFn turns each value into the text shown for it, such as a status
// code into its name. Styles chosen from the value (a badge's variant, an
// icon) still see the value itself.
func (d *TextResolvable[T]) FormatFn(format func(value string, ctx *ctxform.Field[T]) (string, error)) *TextResolvable[T] {
	d.format = format
	return d
}

// Placeholder is the muted text shown when the field has no value. Without
// one, an empty field shows nothing under its label.
func (d *TextResolvable[T]) Placeholder(text string) *TextResolvable[T] {
	tools.SetFieldValue(&d.placeholder, text)
	return d
}

// PlaceholderFn is the callback variant of Placeholder.
func (d *TextResolvable[T]) PlaceholderFn(text func(ctx *ctxform.Field[T]) (string, error)) *TextResolvable[T] {
	tools.SetFieldValue(&d.placeholder, text)
	return d
}

// Copyable lets the reader click a value to copy it to the clipboard.
func (d *TextResolvable[T]) Copyable(on ...bool) *TextResolvable[T] {
	tools.SetFieldValue(&d.copyable, len(on) == 0 || on[0])
	return d
}

// CopyableFn is the callback variant of Copyable.
func (d *TextResolvable[T]) CopyableFn(copyable func(ctx *ctxform.Field[T]) (bool, error)) *TextResolvable[T] {
	tools.SetFieldValue(&d.copyable, copyable)
	return d
}

// END GENERATED METHODS
