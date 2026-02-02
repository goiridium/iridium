package components

import (
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field/constants"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/types"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type SelectResolvable[T core.Model, Val types.Value] struct {
	*field.BaseFormFieldResolvable[T]
	SearchableBool               util.Resolvable[*ctxPage.Field[T], bool]
	ScrollableBool               util.Resolvable[*ctxPage.Field[T], bool]
	MultipleBool                 util.Resolvable[*ctxPage.Field[T], bool]
	OptionsArr                   util.Resolvable[*ctxPage.Field[T], collections.IOrderedMap[string, string]]
	GroupedOptionsArr            util.Resolvable[*ctxPage.Field[T], collections.IOrderedMap[string, collections.IOrderedMap[string, string]]]
	NativeBool                   bool
	RemoteSearchDebounceMsInt    util.Resolvable[*ctxPage.Field[T], uint]
	PlaceholderStr               util.Resolvable[*ctxPage.Field[T], string]
	NoResultsStr                 util.Resolvable[*ctxPage.Field[T], string]
	NullableSingleBool           util.Resolvable[*ctxPage.Field[T], bool]
	SearchResultsCallback        func(ctx *context.SelectSearch) (collections.IOrderedMap[string, string], error)
	GroupedSearchResultsCallback func(ctx *context.SelectSearch) (collections.IOrderedMap[string, map[string]string], error)
	OptionLabelFromValueCallback func(ctx *ctxPage.Field[T], value string) (string, error)
	SearchesRemoteBool           bool
	MaxCountInt                  util.Resolvable[*ctxPage.Field[T], int]
	MinCountInt                  util.Resolvable[*ctxPage.Field[T], int]
}

func NewSelectResolvable[T core.Model](name string) *SelectResolvable[T, string] {
	sr := &SelectResolvable[T, string]{
		BaseFormFieldResolvable:   field.NewBaseFormFieldResolvable[T](name),
		RemoteSearchDebounceMsInt: util.Resolvable[*ctxPage.Field[T], uint]{StaticValue: 500, IsStatic: true},
		OptionLabelFromValueCallback: func(ctx *ctxPage.Field[T], value string) (string, error) {
			return value, nil
		},
		OptionsArr:        util.Resolvable[*ctxPage.Field[T], collections.IOrderedMap[string, string]]{StaticValue: collections.NewOrderedMap[string, string](), IsStatic: true},
		GroupedOptionsArr: util.Resolvable[*ctxPage.Field[T], collections.IOrderedMap[string, collections.IOrderedMap[string, string]]]{StaticValue: collections.NewOrderedMap[string, collections.IOrderedMap[string, string]](), IsStatic: true},
		PlaceholderStr:    util.Resolvable[*ctxPage.Field[T], string]{StaticValue: constants.SelectPlaceholder, IsStatic: true},
		NoResultsStr:      util.Resolvable[*ctxPage.Field[T], string]{StaticValue: constants.SelectNoResults, IsStatic: true},
		MaxCountInt:       util.Resolvable[*ctxPage.Field[T], int]{StaticValue: constants.SelectMaxCount, IsStatic: true},
		MinCountInt:       util.Resolvable[*ctxPage.Field[T], int]{StaticValue: constants.SelectMinCount, IsStatic: true},
	}
	return sr
}

// Local

func (s *SelectResolvable[T, Val]) Placeholder(placeholder string) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.PlaceholderStr, placeholder)
	return s
}

func (s *SelectResolvable[T, Val]) PlaceholderFn(fn func(ctx *ctxPage.Field[T]) string) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.PlaceholderStr, fn)
	return s
}

func (s *SelectResolvable[T, Val]) NoResults(noResults string) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.NoResultsStr, noResults)
	return s
}

func (s *SelectResolvable[T, Val]) NoResultsFn(fn func(ctx *ctxPage.Field[T]) string) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.NoResultsStr, fn)
	return s
}

func (s *SelectResolvable[T, Val]) Nullable() *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.NullableSingleBool, true)
	return s
}

func (s *SelectResolvable[T, Val]) NullableFn(fn func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.NullableSingleBool, fn)
	return s
}

func (s *SelectResolvable[T, Val]) Searchable() *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.SearchableBool, true)
	return s
}

func (s *SelectResolvable[T, Val]) SearchableFn(fn func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.SearchableBool, fn)
	return s
}

func (s *SelectResolvable[T, Val]) Scrollable() *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.ScrollableBool, true)
	return s
}

func (s *SelectResolvable[T, Val]) ScrollableFn(fn func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.ScrollableBool, fn)
	return s
}

func (s *SelectResolvable[T, Val]) Multiple() *SelectResolvable[T, Val] {
	if !strings.HasSuffix(s.Name, "[]") {
		s.Name = s.Name + "[]"
	}
	util.SetFieldValue(&s.MultipleBool, true)
	return s
}

func (s *SelectResolvable[T, Val]) MultipleFn(fn func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.MultipleBool, fn)
	return s
}

func (s *SelectResolvable[T, Val]) RemoteSearchDebounceMs(debounce uint) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.RemoteSearchDebounceMsInt, debounce)
	return s
}

func (s *SelectResolvable[T, Val]) RemoteSearchDebounceMsFn(fn func(ctx *ctxPage.Field[T]) uint) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.RemoteSearchDebounceMsInt, fn)
	return s
}

// No Grouping

func (s *SelectResolvable[T, Val]) Options(options []collections.Pair[string, string]) *SelectResolvable[T, Val] {
	col := collections.NewOrderedMapFromPairs(options)
	util.SetFieldValue(&s.OptionsArr, col)
	return s
}

func (s *SelectResolvable[T, Val]) OptionsFn(fn func(ctx *ctxPage.Field[T]) []collections.Pair[string, string]) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.OptionsArr, func(ctx *ctxPage.Field[T]) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(fn(ctx))
	})
	return s
}

func (s *SelectResolvable[T, Val]) OptionsUnordered(options map[string]string) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.OptionsArr, collections.NewUnorderedMap(options))
	return s
}

func (s *SelectResolvable[T, Val]) OptionsUnorderedFn(fn func(ctx *ctxPage.Field[T]) map[string]string) *SelectResolvable[T, Val] {
	util.SetFieldValue(
		&s.OptionsArr, func(ctx *ctxPage.Field[T]) collections.IOrderedMap[string, string] {
			return collections.NewUnorderedMap(fn(ctx))
		},
	)
	return s
}

func (s *SelectResolvable[T, Val]) SearchResultsUsing(fn func(ctx *context.SelectSearch) (collections.IOrderedMap[string, string], error)) *SelectResolvable[T, Val] {
	s.SearchesRemoteBool = true
	// TODO - I am sure there are better ways than jumping off the nested actions for a nested route that returns content. This seems sloppy.
	s.Actionable.Register(
		"search/"+s.Name,
		func(route string, mux wrapper.IMux) {
			s.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*SelectResolvable[T, Val], *context.SelectSearch](
				route,
				func(ctx *context.SelectSearch) {
					comp, err := bootstrap.ResolveComponentFromResolvableWithContext[*SelectResolvable[T, Val], collections.IOrderedMap[string, string], *context.SelectSearch](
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
	s.SearchResultsCallback = fn
	return s
}

// Grouping

func (s *SelectResolvable[T, Val]) Native() *SelectResolvable[T, Val] {
	s.Actionable.ClearActions()
	s.NativeBool = true
	return s
}

func (s *SelectResolvable[T, Val]) OptionLabelFromValue(fn func(ctx *ctxPage.Field[T], value string) (string, error)) *SelectResolvable[T, Val] {
	s.OptionLabelFromValueCallback = fn
	return s
}

func (s *SelectResolvable[T, Val]) SearchDebounce(debounce string) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.DebounceMsInt, debounce)
	return s
}

func (s *SelectResolvable[T, Val]) SearchDebounceFn(fn func(ctx *ctxPage.Field[T]) string) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.DebounceMsInt, fn)
	return s
}

func (s *SelectResolvable[T, Val]) Max(max int) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.MaxCountInt, max)
	return s
}

func (s *SelectResolvable[T, Val]) MaxFn(fn func(ctx *ctxPage.Field[T]) int) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.MaxCountInt, fn)
	return s
}

func (s *SelectResolvable[T, Val]) Min(min int) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.MinCountInt, min)
	return s
}

func (s *SelectResolvable[T, Val]) MinFn(fn func(ctx *ctxPage.Field[T]) int) *SelectResolvable[T, Val] {
	util.SetFieldValue(&s.MinCountInt, fn)
	return s
}

func (s *SelectResolvable[T, Val]) Resolve(ctx *ctxPage.Field[T]) field.IFormField {
	if s.NativeBool {
		return bootstrap.MustResolveConcreteWithContext[*SelectResolvable[T, Val], *SelectNativeConcrete, *ctxPage.Field[T]](
			ctx, resolvers.SelectNativeResolver, s,
		)
	} else {
		return bootstrap.MustResolveConcreteWithContext[*SelectResolvable[T, Val], *SelectConcrete, *ctxPage.Field[T]](
			ctx, resolvers.SelectResolver, s,
		)
	}
}

func (i *SelectResolvable[T, Val]) Copy() field.IFormFieldResolvable[T] {
	logger.Debug("copying select")
	copied := &SelectResolvable[T, Val]{
		BaseFormFieldResolvable:      i.BaseFormFieldResolvable.Copy(),
		SearchableBool:               i.SearchableBool,
		ScrollableBool:               i.ScrollableBool,
		MultipleBool:                 i.MultipleBool,
		PlaceholderStr:               i.PlaceholderStr,
		NoResultsStr:                 i.NoResultsStr,
		OptionsArr:                   i.OptionsArr,
		GroupedOptionsArr:            i.GroupedOptionsArr,
		NativeBool:                   i.NativeBool,
		RemoteSearchDebounceMsInt:    i.RemoteSearchDebounceMsInt,
		SearchResultsCallback:        i.SearchResultsCallback,
		GroupedSearchResultsCallback: i.GroupedSearchResultsCallback,
		OptionLabelFromValueCallback: i.OptionLabelFromValueCallback,
		MaxCountInt:                  i.MaxCountInt,
		MinCountInt:                  i.MinCountInt,
	}
	return copied.reregisterActions()
}

func (s *SelectResolvable[T, Val]) reregisterActions() *SelectResolvable[T, Val] {
	logger.Debug("reregistering actions for select")
	if s.SearchResultsCallback != nil {
		return s.SearchResultsUsing(s.SearchResultsCallback)
	}
	return s
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *SelectResolvable[T, Val]) Live() *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *SelectResolvable[T, Val]) LiveFn(value func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *SelectResolvable[T, Val]) DebounceMs(debounce uint) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *SelectResolvable[T, Val]) DebounceMsFn(debounce func(ctx *ctxPage.Field[T]) uint) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *SelectResolvable[T, Val]) Label(label string) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *SelectResolvable[T, Val]) LabelFn(label func(ctx *ctxPage.Field[T]) string) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *SelectResolvable[T, Val]) DefaultValue(value Val) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, types.ToStringArr(value))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *SelectResolvable[T, Val]) DefaultValueFn(fn func(ctx *ctxPage.Field[T]) string) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.DefaultValueArr, fieldUtil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *SelectResolvable[T, Val]) Disabled() *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *SelectResolvable[T, Val]) DisabledFn(value func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *SelectResolvable[T, Val]) ReadOnly() *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *SelectResolvable[T, Val]) ReadOnlyFn(value func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *SelectResolvable[T, Val]) ColumnSpanFixed(spans int) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *SelectResolvable[T, Val]) ColumnSpanFixedFn(spans func(ctx *ctxPage.Field[T]) int) *SelectResolvable[T, Val] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxPage.Field[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *SelectResolvable[T, Val]) ColumnSpan(spans map[string]int) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *SelectResolvable[T, Val]) ColumnSpanFn(spans func(ctx *ctxPage.Field[T]) map[string]int) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *SelectResolvable[T, Val]) ColumnSpanFull() *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *SelectResolvable[T, Val]) Attributes(attributes templ.Attributes) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *SelectResolvable[T, Val]) AttributesFn(attributes func(ctx *ctxPage.Field[T]) templ.Attributes) *SelectResolvable[T, Val] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeFillArr for using with single value fields like text inputs or switches.
func (r *SelectResolvable[T, Val]) MutateStateBeforeFill(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *SelectResolvable[T, Val] {
	r.MutateStateBeforeFillFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeValidateArr for using with single value fields like text inputs or switches.
func (r *SelectResolvable[T, Val]) MutateStateBeforeValidate(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *SelectResolvable[T, Val] {
	r.MutateStateBeforeValidateFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a convenience wrapper for AfterStateUpdatedArr for using with single value fields like text inputs or switches.
func (r *SelectResolvable[T, Val]) AfterStateUpdated(fn func(state Val, ctx *ctxPage.Field[T]) (Val, error)) *SelectResolvable[T, Val] {
	r.AfterStateUpdatedFn = fieldUtil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdatedArr is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field context's ctx.Set() or
// ctx.SetArr() methods will run the updated fields AfterStateUpdated callback. This can chain infinitely (please be cautious).
func (r *SelectResolvable[T, Val]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *SelectResolvable[T, Val] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *SelectResolvable[T, Val]) Inline() *SelectResolvable[T, Val] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *SelectResolvable[T, Val]) InlineFn(value func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T, Val] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *SelectResolvable[T, Val]) Hidden() *SelectResolvable[T, Val] {
	util.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *SelectResolvable[T, Val]) HiddenFn(value func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T, Val] {
	util.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *SelectResolvable[T, Val]) Rules(fns ...*rules.Rule) *SelectResolvable[T, Val] {
	r.ValidationRulesArr = fns
	return r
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

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *SelectResolvable[T, Val]) Required() *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (r *SelectResolvable[T, Val]) RequiredIf(field, equals string) *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
	return r
}

func (r *SelectResolvable[T, Val]) RequiredWith(fields ...string) *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
	return r
}

func (r *SelectResolvable[T, Val]) Filled() *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Filled())
	return r
}

func (r *SelectResolvable[T, Val]) Prohibited() *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

func (r *SelectResolvable[T, Val]) Prohibits(other string) *SelectResolvable[T, Val] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

func (ir *SelectResolvable[T, Val]) ArrayContains(needle string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}
func (ir *SelectResolvable[T, Val]) ArrayDoesntContain(needle string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}
func (ir *SelectResolvable[T, Val]) ArrayDistinct() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}
func (ir *SelectResolvable[T, Val]) ArrayMinCount(min int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}
func (ir *SelectResolvable[T, Val]) ArrayMaxCount(max int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}
func (ir *SelectResolvable[T, Val]) ArrayCountBetween(min, max int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

func (ir *SelectResolvable[T, Val]) Accepted() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Accepted())
	return ir
}
func (ir *SelectResolvable[T, Val]) AcceptedIf(field string, equals string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIf(field, equals))
	return ir
}
func (ir *SelectResolvable[T, Val]) Boolean() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Boolean())
	return ir
}
func (ir *SelectResolvable[T, Val]) Declined() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Declined())
	return ir
}
func (ir *SelectResolvable[T, Val]) DeclinedIf(field string, equals string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIf(field, equals))
	return ir
}

func (ir *SelectResolvable[T, Val]) DateAfter(min time.Time) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfter(min))
	return ir
}
func (ir *SelectResolvable[T, Val]) DateAfterOrEqual(min time.Time) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfterOrEqual(min))
	return ir
}
func (ir *SelectResolvable[T, Val]) DateBefore(max time.Time) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBefore(max))
	return ir
}
func (ir *SelectResolvable[T, Val]) DateBeforeOrEqual(max time.Time) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBeforeOrEqual(max))
	return ir
}
func (ir *SelectResolvable[T, Val]) DateEquals(exact time.Time) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateEquals(exact))
	return ir
}

func (ir *SelectResolvable[T, Val]) Numeric() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}
func (ir *SelectResolvable[T, Val]) Decimals(maxPlaces int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}
func (ir *SelectResolvable[T, Val]) Integer() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Integer())
	return ir
}
func (ir *SelectResolvable[T, Val]) NumberBetween(min, max float64) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}
func (ir *SelectResolvable[T, Val]) Digits(length int) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}
func (ir *SelectResolvable[T, Val]) EqualsInteger(target int64) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}
func (ir *SelectResolvable[T, Val]) Equals(target float64, epsilon ...float64) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}
func (ir *SelectResolvable[T, Val]) GreaterThan(target float64) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}
func (ir *SelectResolvable[T, Val]) GreaterThanOrEqual(target float64, epsilon ...float64) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}
func (ir *SelectResolvable[T, Val]) LessThan(target float64) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}
func (ir *SelectResolvable[T, Val]) LessThanOrEqual(target float64, epsilon ...float64) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

func (ir *SelectResolvable[T, Val]) Alpha() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}
func (ir *SelectResolvable[T, Val]) AlphaNumeric() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}
func (ir *SelectResolvable[T, Val]) AlphaDash() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}
func (ir *SelectResolvable[T, Val]) Ascii() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}
func (ir *SelectResolvable[T, Val]) DoesntEndWith(suffixes ...string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}
func (ir *SelectResolvable[T, Val]) EndsWith(suffixes ...string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}
func (ir *SelectResolvable[T, Val]) Lowercase() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}
func (ir *SelectResolvable[T, Val]) Uppercase() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}
func (ir *SelectResolvable[T, Val]) Same(other string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}
func (ir *SelectResolvable[T, Val]) StartsWith(prefixes ...string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}
func (ir *SelectResolvable[T, Val]) Email() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Email())
	return ir
}
func (ir *SelectResolvable[T, Val]) In(allowed ...string) *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}
func (ir *SelectResolvable[T, Val]) IPAddress() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}
func (ir *SelectResolvable[T, Val]) Json() *SelectResolvable[T, Val] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Json())
	return ir
}

func (ir *SelectResolvable[T, Val]) NoImplicitRules() *SelectResolvable[T, Val] {
	ir.ImplicitRulesBool = false
	return ir
}

// END GENERATED METHODS
