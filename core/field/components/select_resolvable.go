package components

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/core/types"
	"github.com/iridiumgo/iridium/i18n"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type SelectResolvable[T core.Model, Val types.Value] struct {
	*field.BaseFormFieldResolvable[T]
	*bfield.SelectBlockResolvable[*ctxForm.Field[T]]
}

func NewSelectResolvable[T core.Model, Val types.Value](name string) *SelectResolvable[T, Val] {
	sr := &SelectResolvable[T, Val]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		SelectBlockResolvable:   bfield.NewSelectBlockResolvable[*ctxForm.Field[T]](),
	}
	return sr
}

// Placeholder sets the greyed-out hint text shown when no option is
// selected.  Empty string falls back to the framework's default
// ("Select an option").
func (s *SelectResolvable[T, Val]) Placeholder(placeholder string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.PlaceholderStr, placeholder)
	return s
}

// PlaceholderFn is a callback alias of Placeholder.
func (s *SelectResolvable[T, Val]) PlaceholderFn(fn func(ctx *ctxForm.Field[T]) string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.PlaceholderStr, fn)
	return s
}

// NoResults customizes the message shown inside the dropdown when a
// search yields zero hits.  Defaults to a translated "No results
// found."
func (s *SelectResolvable[T, Val]) NoResults(noResults string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.NoResultsStr, noResults)
	return s
}

// NoResultsFn is the per-request variant of NoResults.
func (s *SelectResolvable[T, Val]) NoResultsFn(fn func(ctx *ctxForm.Field[T]) string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.NoResultsStr, fn)
	return s
}

// Nullable lets a single-select field be cleared back to "no value"
// after an option has been picked, by exposing an X button next to
// the input.
func (s *SelectResolvable[T, Val]) Nullable() *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.NullableSingleBool, true)
	return s
}

// NullableFn is the per-request variant of Nullable.
func (s *SelectResolvable[T, Val]) NullableFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.NullableSingleBool, fn)
	return s
}

// Searchable adds a search input at the top of the dropdown that
// filters the visible options client-side (or via SearchResultsUsing if
// set).
func (s *SelectResolvable[T, Val]) Searchable() *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.SearchableBool, true)
	return s
}

// SearchableFn is the per-request variant of Searchable.
func (s *SelectResolvable[T, Val]) SearchableFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.SearchableBool, fn)
	return s
}

// Scrollable caps the dropdown's height and adds a scrollbar instead
// of letting it grow to fit every option.  Sensible default for any
// list that might exceed viewport height.
func (s *SelectResolvable[T, Val]) Scrollable() *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.ScrollableBool, true)
	return s
}

// ScrollableFn is the per-request variant of Scrollable.
func (s *SelectResolvable[T, Val]) ScrollableFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.ScrollableBool, fn)
	return s
}

// Multiple turns the select into a multi-select.
func (s *SelectResolvable[T, Val]) Multiple() *SelectResolvable[T, Val] {
	if !strings.HasSuffix(s.Name, "[]") {
		newName := s.Name + "[]"
		s.Name = newName
		s.DataSegmentStr = newName
	}
	tools.SetFieldValue(&s.MultipleBool, true)
	return s
}

func (s *SelectResolvable[T, Val]) MultipleFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.MultipleBool, fn)
	return s
}

func (s *SelectResolvable[T, Val]) RemoteSearchDebounceMs(debounce uint) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.RemoteSearchDebounceMsInt, debounce)
	return s
}

func (s *SelectResolvable[T, Val]) RemoteSearchDebounceMsFn(fn func(ctx *ctxForm.Field[T]) uint) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.RemoteSearchDebounceMsInt, fn)
	return s
}

// Options sets the dropdown's options to an explicitly-ordered list of
// (value, label) pairs.
func (s *SelectResolvable[T, Val]) Options(options []collections.Pair[string, string]) *SelectResolvable[T, Val] {
	col := collections.NewOrderedMapFromPairs(options)
	tools.SetFieldValue(&s.OptionsArr, col)
	return s
}

// OptionsOrderedMap sets the dropdown's options directly from an
// already-built ordered map, for callers that have one on hand (e.g. shared
// enum collections) and don't want to convert it back into pairs first.
func (s *SelectResolvable[T, Val]) OptionsOrderedMap(options collections.IOrderedMap[string, string]) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.OptionsArr, options)
	return s
}

// OptionsFn is a callback alias for Options
func (s *SelectResolvable[T, Val]) OptionsFn(fn func(ctx *ctxForm.Field[T]) []collections.Pair[string, string]) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.OptionsArr, func(ctx *ctxForm.Field[T]) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(fn(ctx))
	})
	return s
}

// OptionsUnordered accepts a traditional go map[string]string for options with no guarantee of ordering.
func (s *SelectResolvable[T, Val]) OptionsUnordered(options map[string]string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.OptionsArr, collections.NewUnorderedMap(options))
	return s
}

// OptionsUnorderedFn is the per-request variant of OptionsUnordered.
func (s *SelectResolvable[T, Val]) OptionsUnorderedFn(fn func(ctx *ctxForm.Field[T]) map[string]string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(
		&s.OptionsArr, func(ctx *ctxForm.Field[T]) collections.IOrderedMap[string, string] {
			return collections.NewUnorderedMap(fn(ctx))
		},
	)
	return s
}

func (s *SelectResolvable[T, Val]) SearchResultsUsingUnordered(options map[string]string) *SelectResolvable[T, Val] {
	s.SearchResultsUsing(func(ctx *ctxForm.SelectSearch) ([]collections.Pair[string, string], error) {
		return collections.PairsFromMapUnordered(options), nil
	})
	return s
}

func (s *SelectResolvable[T, Val]) SearchResultsUsing(fn func(ctx *ctxForm.SelectSearch) ([]collections.Pair[string, string], error)) *SelectResolvable[T, Val] {
	s.SearchesRemoteBool = true
	s.SearchResultsCallback = func(ctx *ctxForm.SelectSearch) (collections.IOrderedMap[string, string], error) {
		pairs, err := fn(ctx)
		if err != nil && pairs != nil {
			return nil, err
		}
		return collections.NewOrderedMapFromPairs(pairs), nil
	}

	// I am sure there are better ways than jumping off the nested actions for a nested route that returns content. Possible improvment for the future.
	s.Actionable.Register(
		"search/"+s.Name,
		func(route string, mux wrapper.IMux) {
			logger.Debug("Registering search callback route as %s", route)
			s.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*SelectResolvable[T, Val], *ctxForm.SelectSearch](
				route,
				func(ctx *ctxForm.SelectSearch) {
					comp, err := bootstrap.ResolveComponentFromResolvableWithContext[*SelectResolvable[T, Val], collections.IOrderedMap[string, string], *ctxForm.SelectSearch](
						ctx, resolvers.SelectSearchResolver, views.SelectSearch, s,
					)
					if err != nil {
						ctx.Writer.WriteHeader(http.StatusInternalServerError)
						return
					}
					err = comp.Render(ctx.Request.Context(), ctx.Writer)
					if err != nil {
						ctx.Writer.WriteHeader(http.StatusInternalServerError)
						return
					}
				},
				s,
				mux,
			)
		},
	)
	return s
}

func (s *SelectResolvable[T, Val]) ValidateKey(fn func(ctx *ctxForm.Field[T], value string) bool) *SelectResolvable[T, Val] {
	s.CustomValidationRulesArr = append(s.CustomValidationRulesArr, &rules.CustomRule[T]{
		ValidationCallback: func(ctx *ctxForm.Field[T], value []string) (bool, []string) {
			for _, x := range value {
				if x == "" {
					continue
				}
				if !fn(ctx, x) {
					return false, []string{i18n.T("validation.general")}
				}
			}
			return true, []string{}
		},
	})
	return s
}

// Grouping

func (s *SelectResolvable[T, Val]) Native() *SelectResolvable[T, Val] {
	s.Actionable.ClearActions()
	s.NativeBool = true
	return s
}

func (s *SelectResolvable[T, Val]) OptionLabelFromValue(fn func(ctx *ctxForm.Field[T], value string) (string, error)) *SelectResolvable[T, Val] {
	s.OptionLabelFromValueCallback = fn
	return s
}

func (s *SelectResolvable[T, Val]) SearchDebounce(debounce string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.DebounceMsInt, debounce)
	return s
}

func (s *SelectResolvable[T, Val]) SearchDebounceFn(fn func(ctx *ctxForm.Field[T]) string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.DebounceMsInt, fn)
	return s
}

func (s *SelectResolvable[T, Val]) Max(max int) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.MaxCountInt, max)
	return s
}

func (s *SelectResolvable[T, Val]) MaxFn(fn func(ctx *ctxForm.Field[T]) int) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.MaxCountInt, fn)
	return s
}

func (s *SelectResolvable[T, Val]) Min(min int) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.MinCountInt, min)
	return s
}

func (s *SelectResolvable[T, Val]) MinFn(fn func(ctx *ctxForm.Field[T]) int) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.MinCountInt, fn)
	return s
}

func (s *SelectResolvable[T, Val]) PrefixIcon(i *icon.Icon) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.PrefixIconObj, i)
	return s
}

func (s *SelectResolvable[T, Val]) PrefixIconFn(fn func(ctx *ctxForm.Field[T]) *icon.Icon) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.PrefixIconObj, fn)
	return s
}

func (s *SelectResolvable[T, Val]) PostfixIcon(i *icon.Icon) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.PostfixIconObj, i)
	return s
}

func (s *SelectResolvable[T, Val]) PostfixIconFn(fn func(ctx *ctxForm.Field[T]) *icon.Icon) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&s.PostfixIconObj, fn)
	return s
}

func (s *SelectResolvable[T, Val]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	if s.NativeBool {
		return bootstrap.MustResolveConcreteWithContext[*SelectResolvable[T, Val], *SelectNativeConcrete, *ctxForm.Field[T]](
			ctx, resolvers.SelectNativeResolver, s,
		)
	} else {
		return bootstrap.MustResolveConcreteWithContext[*SelectResolvable[T, Val], *SelectConcrete, *ctxForm.Field[T]](
			ctx, resolvers.SelectResolver, s,
		)
	}
}

func (i *SelectResolvable[T, Val]) Copy() field.IFormFieldResolvable[T] {
	copied := &SelectResolvable[T, Val]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		SelectBlockResolvable:   i.SelectBlockResolvable.Clone(),
	}
	return copied
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

func (r *SelectResolvable[T, Val]) Relationship(relation field.Relationship) *SelectResolvable[T, Val] {
	r.RelationshipObj = relation
	return r
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *SelectResolvable[T, Val]) Live() *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *SelectResolvable[T, Val]) LiveFn(value func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *SelectResolvable[T, Val]) DebounceMs(debounce uint) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *SelectResolvable[T, Val]) DebounceMsFn(debounce func(ctx *ctxForm.Field[T]) uint) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *SelectResolvable[T, Val]) Label(label string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *SelectResolvable[T, Val]) LabelFn(label func(ctx *ctxForm.Field[T]) string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// Tooltip is a method to set the tooltip for a particular field
func (r *SelectResolvable[T, Val]) Tooltip(tip string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.TooltipStr, tip)
	return r
}

// TooltipFn is a callback alias for Tooltip
func (r *SelectResolvable[T, Val]) TooltipFn(fn func(ctx *ctxForm.Field[T]) string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.TooltipStr, fn)
	return r
}

// Description is a method to set the description for a particular field
func (r *SelectResolvable[T, Val]) Description(description string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.DescriptionStr, description)
	return r
}

// DescriptionFn is a callback alias for Description
func (r *SelectResolvable[T, Val]) DescriptionFn(fn func(ctx *ctxForm.Field[T]) string) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.DescriptionStr, fn)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *SelectResolvable[T, Val]) DefaultValue(value Val) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.DefaultValueArr, types.ToStringArr(value))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *SelectResolvable[T, Val]) DefaultValueFn(fn func(ctx *ctxForm.Field[T]) Val) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *SelectResolvable[T, Val]) Disabled() *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *SelectResolvable[T, Val]) DisabledFn(value func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *SelectResolvable[T, Val]) ReadOnly() *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *SelectResolvable[T, Val]) ReadOnlyFn(value func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *SelectResolvable[T, Val]) ColumnSpanFixed(spans int) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *SelectResolvable[T, Val]) ColumnSpanFixedFn(spans func(ctx *ctxForm.Field[T]) int) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxForm.Field[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *SelectResolvable[T, Val]) ColumnSpan(spans map[string]int) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *SelectResolvable[T, Val]) ColumnSpanFn(spans func(ctx *ctxForm.Field[T]) map[string]int) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *SelectResolvable[T, Val]) ColumnSpanFull() *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *SelectResolvable[T, Val]) Attributes(attributes templ.Attributes) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *SelectResolvable[T, Val]) AttributesFn(attributes func(ctx *ctxForm.Field[T]) templ.Attributes) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeValidate allows you to modify the field's state on inital form load.
func (r *SelectResolvable[T, Val]) MutateStateBeforeFill(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *SelectResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fieldUtil.FieldStateTypeConverter(fn, false)
	return r
}

// MutateStateBeforeValidate allows you to modify the field's state prior to running validation Rules.
func (r *SelectResolvable[T, Val]) MutateStateBeforeValidate(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error)) *SelectResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fieldUtil.FieldStateTypeConverter(fn, false)
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field 'Set'
// method will run the updated fields AfterStateUpdated callback.
func (r *SelectResolvable[T, Val]) AfterStateUpdated(fn func(state Val, ctx *ctxForm.Field[T]) (Val, error), skipEmptyValues ...bool) *SelectResolvable[T, Val] {
	r.AfterStateUpdatedFn = fieldUtil.FieldStateTypeConverter(fn, skipEmptyValues...)
	return r
}

// AfterStateUpdatedArr functions the same as AfterStateUpdated it does NO type casting on your behalf. You handle the underlying
// value of the field directly.
func (r *SelectResolvable[T, Val]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxForm.Field[T]) ([]string, error)) *SelectResolvable[T, Val] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *SelectResolvable[T, Val]) Inline() *SelectResolvable[T, Val] {
	tools.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *SelectResolvable[T, Val]) InlineFn(value func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (ir *SelectResolvable[T, Val]) Hidden() *SelectResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *SelectResolvable[T, Val]) HiddenFn(value func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (ir *SelectResolvable[T, Val]) Visible(con ...bool) *SelectResolvable[T, Val] {
	if len(con) > 0 {
		tools.SetFieldValue(&ir.HiddenBool, !con[0])
		return ir
	}
	tools.SetFieldValue(&ir.HiddenBool, false)
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *SelectResolvable[T, Val]) VisibleFn(value func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&ir.HiddenBool, func(ctx *ctxForm.Field[T]) bool {
		return !value(ctx)
	})
	return ir
}

// MaxLength validates that the field value does not exceed the given length.
func (ir *SelectResolvable[T, Val]) MaxLength(length int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLength(length))
	return ir
}

func (ir *SelectResolvable[T, Val]) MaxLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// ExactLength validates that the field value is exactly the given length.
func (ir *SelectResolvable[T, Val]) ExactLength(length int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

func (ir *SelectResolvable[T, Val]) ExactLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

func (r *SelectResolvable[T, Val]) Prohibits(other string) *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

func (r *SelectResolvable[T, Val]) ProhibitsFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return r
}

func (ir *SelectResolvable[T, Val]) NoImplicitRules() *SelectResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

func (ir *SelectResolvable[T, Val]) Single() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Single())
	return ir
}

func (ir *SelectResolvable[T, Val]) SingleFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Single()))
	return ir
}

// LengthBetween validates that the field value length is between min and max (inclusive).
func (ir *SelectResolvable[T, Val]) LengthBetween(min, max int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

func (ir *SelectResolvable[T, Val]) LengthBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) Is(expected []string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Is(expected))
	return ir
}

func (ir *SelectResolvable[T, Val]) IsFn(fn func(ctx *ctxForm.Field[T]) (expected []string, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) CustomRules(rs ...rules.CustomValidationCallback[T]) *SelectResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.Custom[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

func (ir *SelectResolvable[T, Val]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *SelectResolvable[T, Val] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

func (r *SelectResolvable[T, Val]) Prohibited() *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

func (r *SelectResolvable[T, Val]) ProhibitedFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Prohibited()))
	return r
}

// TODO - update with typing conversions!
func (ir *SelectResolvable[T, Val]) In(allowed ...string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

func (ir *SelectResolvable[T, Val]) InFn(fn func(ctx *ctxForm.Field[T]) (allowed []string, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// MinLength validates that the field value is at least the given length.
func (ir *SelectResolvable[T, Val]) MinLength(length int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
	return ir
}

func (ir *SelectResolvable[T, Val]) MinLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *SelectResolvable[T, Val]) Rules(fns ...*rules.Rule) *SelectResolvable[T, Val] {
	r.ValidationRulesArr = fns
	return r
}

func (r *SelectResolvable[T, Val]) RulesFn(fn func(ctx *ctxForm.Field[T]) []*rules.Rule) *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule](fn)))
	return r
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *SelectResolvable[T, Val]) Required() *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (r *SelectResolvable[T, Val]) RequiredFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Required()))
	return r
}

func (ir *SelectResolvable[T, Val]) Same(other string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

func (ir *SelectResolvable[T, Val]) SameFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

// TODO - update with typing conversions!
func (ir *SelectResolvable[T, Val]) NotIn(disallowed ...string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

func (ir *SelectResolvable[T, Val]) NotInFn(fn func(ctx *ctxForm.Field[T]) (disallowed []string, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayMinCount(min int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayMinCountFn(fn func(ctx *ctxForm.Field[T]) (min int, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayMaxCount(max int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayMaxCountFn(fn func(ctx *ctxForm.Field[T]) (max int, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayCountBetween(min, max int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayCountBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayContains(needle string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayContainsFn(fn func(ctx *ctxForm.Field[T]) (needle string, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContainsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayDoesntContain(needle string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayDoesntContainFn(fn func(ctx *ctxForm.Field[T]) (needle string, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContainFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayDistinct() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayDistinctFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.ArrayDistinct()))
	return ir
}

// ArrayCount validates that the array has exactly the given number of elements.
func (ir *SelectResolvable[T, Val]) ArrayCount(count int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCount(count))
	return ir
}

func (ir *SelectResolvable[T, Val]) ArrayCountFn(fn func(ctx *ctxForm.Field[T]) (count int, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) Alpha() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}

func (ir *SelectResolvable[T, Val]) AlphaFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Alpha()))
	return ir
}

func (ir *SelectResolvable[T, Val]) AlphaDash() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}

func (ir *SelectResolvable[T, Val]) AlphaDashFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.AlphaDash()))
	return ir
}

func (ir *SelectResolvable[T, Val]) Ascii() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}

func (ir *SelectResolvable[T, Val]) AsciiFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Ascii()))
	return ir
}

func (ir *SelectResolvable[T, Val]) DoesntEndWith(suffixes ...string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}

func (ir *SelectResolvable[T, Val]) DoesntEndWithFn(fn func(ctx *ctxForm.Field[T]) (suffixes []string, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) EndsWith(suffixes ...string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}

func (ir *SelectResolvable[T, Val]) EndsWithFn(fn func(ctx *ctxForm.Field[T]) (suffixes []string, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) Uppercase() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}

func (ir *SelectResolvable[T, Val]) UppercaseFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Uppercase()))
	return ir
}

func (ir *SelectResolvable[T, Val]) DoesntStartWith(prefixes ...string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWith(prefixes...))
	return ir
}

func (ir *SelectResolvable[T, Val]) DoesntStartWithFn(fn func(ctx *ctxForm.Field[T]) (prefixes []string, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) Email() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Email())
	return ir
}

// EmailFn conditionally applies the Email rule: it runs only when the callback
// returns true at validation time.
func (ir *SelectResolvable[T, Val]) EmailFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Email()))
	return ir
}

func (ir *SelectResolvable[T, Val]) AlphaNumeric() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}

func (ir *SelectResolvable[T, Val]) AlphaNumericFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.AlphaNumeric()))
	return ir
}

func (ir *SelectResolvable[T, Val]) Lowercase() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}

func (ir *SelectResolvable[T, Val]) LowercaseFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Lowercase()))
	return ir
}

func (ir *SelectResolvable[T, Val]) StartsWith(prefixes ...string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}

func (ir *SelectResolvable[T, Val]) StartsWithFn(fn func(ctx *ctxForm.Field[T]) (prefixes []string, run bool)) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

func (ir *SelectResolvable[T, Val]) IPAddress() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}

func (ir *SelectResolvable[T, Val]) IPAddressFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.IPAddress()))
	return ir
}

func (ir *SelectResolvable[T, Val]) Json() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Json())
	return ir
}

func (ir *SelectResolvable[T, Val]) JsonFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Json()))
	return ir
}

// END GENERATED METHODS
