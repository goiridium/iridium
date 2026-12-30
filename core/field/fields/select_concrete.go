package fields

import (
	stdcontext "context"
	"github.com/goiridium/iridium/core/tools"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type SelectConcrete struct {
	*field.BaseFormFieldConcrete
	*bfield.SelectBlock
	HasCustomKeyValidation bool
}

func NewSelectConcrete(name string, contexts ...stdcontext.Context) *SelectConcrete {
	return &SelectConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		SelectBlock:           bfield.NewSelectBlock(contexts...),
	}
}

func (i *SelectConcrete) GetName() string {
	return i.DataPathStr
}

func (i *SelectConcrete) Options(options []collections.Pair[string, string]) *SelectConcrete {
	i.OptionsMap = collections.NewOrderedMapFromPairs(options)
	return i
}

func (i *SelectConcrete) OptionsUnordered(options map[string]string) *SelectConcrete {
	i.OptionsMap = collections.NewUnorderedMap(options)
	return i
}

func (i *SelectConcrete) DefaultValue(value string) *SelectConcrete {
	i.AlpineKeysArr = []string{value}
	// try to get label
	label := value
	if i.OptionsMap == nil {
		logger.Assert("SelectConcrete.DefaultValue: the options map is nil (Options was given a nil map)")
	} else if optionLabel, ok := i.OptionsMap.Get(value); ok {
		label = optionLabel
	}
	i.AlpineLabelsArr = []string{label}
	return i
}

// Placeholder sets the greyed-out hint text shown when no option is
// selected.  Empty string falls back to the framework's default
// ("Select an option").
func (i *SelectConcrete) Placeholder(placeholder string) *SelectConcrete {
	i.PlaceholderStr = placeholder
	return i
}

// NoResults customizes the message shown inside the dropdown when a
// search yields zero hits.  Defaults to a translated "No results
// found."
func (i *SelectConcrete) NoResults(noResults string) *SelectConcrete {
	i.NoResultsTextStr = noResults
	return i
}

// Nullable lets a select be cleared back to no value. For a multiple select it
// also lowers the implicit minimum selection count from one to zero.
func (i *SelectConcrete) Nullable(on ...bool) *SelectConcrete {
	i.NullableSingleBool = len(on) == 0 || on[0]
	return i
}

// Searchable adds a search input at the top of the dropdown that
// filters the visible options client-side.
func (i *SelectConcrete) Searchable(on ...bool) *SelectConcrete {
	i.SearchableBool = len(on) == 0 || on[0]
	return i
}

// Scrollable caps the dropdown's height and adds a scrollbar instead
// of letting it grow to fit every option. It is the default.
func (i *SelectConcrete) Scrollable(on ...bool) *SelectConcrete {
	i.ScrollableBool = len(on) == 0 || on[0]
	return i
}

// SingleLine keeps a multiple select one line tall: its selected badges stay
// on one row that scrolls sideways instead of wrapping onto new lines.
func (i *SelectConcrete) SingleLine(on ...bool) *SelectConcrete {
	i.SingleLineBool = len(on) == 0 || on[0]
	return i
}

// Multiple turns the select into a multi-select.
func (i *SelectConcrete) Multiple() *SelectConcrete {
	i.MultipleBool = true
	return i
}

// RemoteSearchDebounceMs sets the debounce rate for remote searches.
// RemoteSearchDebounce waits d after the user stops typing before a remote
// search runs.
func (i *SelectConcrete) RemoteSearchDebounce(d time.Duration) *SelectConcrete {
	i.SelectBlock.RemoteSearchDebounceMs = uint(max(tools.Milliseconds(d), 0))
	return i
}

// DisabledOptions keeps the supplied option keys visible while preventing them
// from being selected. The keys must also be present in Options.
func (i *SelectConcrete) DisabledOptions(keys []string) *SelectConcrete {
	i.DisabledOptionKeysArr = keys
	return i
}

// Max caps the number of selectable options on a multiple select.
func (i *SelectConcrete) Max(max int) *SelectConcrete {
	i.MaxCountInt = max
	return i
}

// Min sets the minimum number of selectable options on a multiple select.
func (i *SelectConcrete) Min(min int) *SelectConcrete {
	i.MinCountInt = min
	return i
}

func (i *SelectConcrete) PrefixIcon(icon *icon.Icon) *SelectConcrete {
	i.PrefixIconObj = icon
	return i
}

func (i *SelectConcrete) PostfixIcon(icon *icon.Icon) *SelectConcrete {
	i.PostfixIconObj = icon
	return i
}

func (i *SelectConcrete) GenerateImplicitRules() []rules.IRule {
	if !i.ImplicitRulesBool {
		return []rules.IRule{}
	}

	outRules := i.BaseFormFieldConcrete.GenerateImplicitRules()

	// A remote-search select's options are its first results plus the current
	// keys OptionLabelFromValue knows, so the options rule rejects any other
	// key. ValidateKey replaces that rule with the developer's own check.
	if !i.SearchesRemoteBool || !i.HasCustomKeyValidation {
		outRules = append(outRules, optionsRule(i.DataPathStr, i.OptionsMap, i.DisabledOptionKeysArr))
	}
	if len(i.DisabledOptionKeysArr) > 0 {
		outRules = append(outRules, disabledOptionsRule(i.OptionsMap, i.DisabledOptionKeysArr))
	}

	if i.MultipleBool {
		min := i.MinCountInt
		if i.NullableSingleBool {
			min = 0
		}
		max := i.OptionsMap.Len()
		if i.MaxCountInt > 0 {
			max = i.MaxCountInt
		}
		outRules = append(outRules, rules.ArrayCountBetween(min, max))
	} else {
		outRules = append(outRules, rules.Single())
	}

	return outRules
}

func (i *SelectConcrete) Component() templ.Component {
	if i.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveTypedView(viewname.FormSelect, i)
}

// Attributes allows you to provide custom attributes applied inline to your field's hidden input, the one that
// holds the value. A class goes on the control people see instead.
func (c *SelectConcrete) Attributes(attributes templ.Attributes) *SelectConcrete {
	c.AttributesMap = attributes
	return c
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// Label allows you to set a custom label for your field.
func (c *SelectConcrete) Label(label string) *SelectConcrete {
	c.LabelStr = label
	return c
}

// Tooltip is a method to set the tooltip for a particular field
func (c *SelectConcrete) Tooltip(tip string) *SelectConcrete {
	c.TooltipStr = tip
	return c
}

// Description is a method to set the description for a particular field
func (c *SelectConcrete) Description(description string) *SelectConcrete {
	c.DescriptionStr = description
	return c
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label.
func (c *SelectConcrete) Required(on ...bool) *SelectConcrete {
	c.RequiredBool = len(on) == 0 || on[0]
	return c
}

// HideRequired hides the required indicator without changing validation.
func (c *SelectConcrete) HideRequired(on ...bool) *SelectConcrete {
	c.HideRequiredBool = len(on) == 0 || on[0]
	return c
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (c *SelectConcrete) Disabled(on ...bool) *SelectConcrete {
	c.DisabledBool = len(on) == 0 || on[0]
	return c
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (c *SelectConcrete) ReadOnly(on ...bool) *SelectConcrete {
	c.ReadOnlyBool = len(on) == 0 || on[0]
	return c
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model. Its rules still run while it is read-only, since that
// value is saved.
func (c *SelectConcrete) Dehydrated(on ...bool) *SelectConcrete {
	c.DehydratedBool = len(on) == 0 || on[0]
	return c
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (c *SelectConcrete) Live(on ...bool) *SelectConcrete {
	c.LiveBool = len(on) == 0 || on[0]
	return c
}

// Debounce waits d after the last change before a Live field sends it.
func (c *SelectConcrete) Debounce(d time.Duration) *SelectConcrete {
	c.DebounceMsInt = uint(max(tools.Milliseconds(d), 0))
	return c
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (c *SelectConcrete) ColumnSpan(spans any) *SelectConcrete {
	c.BaseFieldConcrete.ColumnSpan(spans)
	return c
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (c *SelectConcrete) ColumnSpanFixed(spans int) *SelectConcrete {
	c.ColumnSpanMap = map[string]int{"xs": spans}
	return c
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (c *SelectConcrete) ColumnSpanFull(on ...bool) *SelectConcrete {
	if len(on) > 0 && !on[0] {
		c.ColumnSpanMap = nil
		return c
	}
	c.ColumnSpanMap = map[string]int{}
	return c
}

// Inline will make your label sit inline with the field input instead of above it.
func (c *SelectConcrete) Inline(on ...bool) *SelectConcrete {
	c.InlineBool = len(on) == 0 || on[0]
	return c
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (c *SelectConcrete) Hidden(on ...bool) *SelectConcrete {
	c.HiddenBool = len(on) == 0 || on[0]
	return c
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (c *SelectConcrete) Visible(on ...bool) *SelectConcrete {
	c.HiddenBool = len(on) > 0 && !on[0]
	return c
}

// NoImplicitRules disables any automatically-applied validation rules for this field.
func (c *SelectConcrete) NoImplicitRules(on ...bool) *SelectConcrete {
	c.ImplicitRulesBool = len(on) > 0 && !on[0]
	return c
}

// END GENERATED METHODS
