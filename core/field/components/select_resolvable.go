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
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type SelectResolvable[T core.Model] struct {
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

func NewSelectResolvable[T core.Model](name string) *SelectResolvable[T] {
	sr := &SelectResolvable[T]{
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

func (s *SelectResolvable[T]) Placeholder(placeholder string) *SelectResolvable[T] {
	util.SetFieldValue(&s.PlaceholderStr, placeholder)
	return s
}

func (s *SelectResolvable[T]) PlaceholderFn(fn func(ctx *ctxPage.Field[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&s.PlaceholderStr, fn)
	return s
}

func (s *SelectResolvable[T]) NoResults(noResults string) *SelectResolvable[T] {
	util.SetFieldValue(&s.NoResultsStr, noResults)
	return s
}

func (s *SelectResolvable[T]) NoResultsFn(fn func(ctx *ctxPage.Field[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&s.NoResultsStr, fn)
	return s
}

func (s *SelectResolvable[T]) Nullable() *SelectResolvable[T] {
	util.SetFieldValue(&s.NullableSingleBool, true)
	return s
}

func (s *SelectResolvable[T]) NullableFn(fn func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&s.NullableSingleBool, fn)
	return s
}

func (s *SelectResolvable[T]) Searchable() *SelectResolvable[T] {
	util.SetFieldValue(&s.SearchableBool, true)
	return s
}

func (s *SelectResolvable[T]) SearchableFn(fn func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&s.SearchableBool, fn)
	return s
}

func (s *SelectResolvable[T]) Scrollable() *SelectResolvable[T] {
	util.SetFieldValue(&s.ScrollableBool, true)
	return s
}

func (s *SelectResolvable[T]) ScrollableFn(fn func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&s.ScrollableBool, fn)
	return s
}

func (s *SelectResolvable[T]) Multiple() *SelectResolvable[T] {
	if !strings.HasSuffix(s.Name, "[]") {
		s.Name = s.Name + "[]"
	}
	util.SetFieldValue(&s.MultipleBool, true)
	return s
}

func (s *SelectResolvable[T]) MultipleFn(fn func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&s.MultipleBool, fn)
	return s
}

func (s *SelectResolvable[T]) RemoteSearchDebounceMs(debounce uint) *SelectResolvable[T] {
	util.SetFieldValue(&s.RemoteSearchDebounceMsInt, debounce)
	return s
}

func (s *SelectResolvable[T]) RemoteSearchDebounceMsFn(fn func(ctx *ctxPage.Field[T]) uint) *SelectResolvable[T] {
	util.SetFieldValue(&s.RemoteSearchDebounceMsInt, fn)
	return s
}

// No Grouping

func (s *SelectResolvable[T]) Options(options []collections.Pair[string, string]) *SelectResolvable[T] {
	col := collections.NewOrderedMapFromPairs(options)
	util.SetFieldValue(&s.OptionsArr, col)
	return s
}

func (s *SelectResolvable[T]) OptionsFn(fn func(ctx *ctxPage.Field[T]) []collections.Pair[string, string]) *SelectResolvable[T] {
	util.SetFieldValue(&s.OptionsArr, func(ctx *ctxPage.Field[T]) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(fn(ctx))
	})
	return s
}

func (s *SelectResolvable[T]) OptionsUnordered(options map[string]string) *SelectResolvable[T] {
	util.SetFieldValue(&s.OptionsArr, collections.NewUnorderedMap(options))
	return s
}

func (s *SelectResolvable[T]) OptionsUnorderedFn(fn func(ctx *ctxPage.Field[T]) map[string]string) *SelectResolvable[T] {
	util.SetFieldValue(
		&s.OptionsArr, func(ctx *ctxPage.Field[T]) collections.IOrderedMap[string, string] {
			return collections.NewUnorderedMap(fn(ctx))
		},
	)
	return s
}

func (s *SelectResolvable[T]) SearchResultsUsing(fn func(ctx *context.SelectSearch) (collections.IOrderedMap[string, string], error)) *SelectResolvable[T] {
	s.SearchesRemoteBool = true
	// TODO - I am sure there are better ways than jumping off the nested actions for a nested route that returns content. This seems sloppy.
	s.Actionable.Register(
		"search/"+s.Name,
		func(route string, mux wrapper.IMux) {
			s.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*SelectResolvable[T], *context.SelectSearch](
				route,
				func(ctx *context.SelectSearch) {
					comp, err := bootstrap.ResolveComponentFromResolvableWithContext[*SelectResolvable[T], collections.IOrderedMap[string, string], *context.SelectSearch](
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

func (s *SelectResolvable[T]) Native() *SelectResolvable[T] {
	s.Actionable.ClearActions()
	s.NativeBool = true
	return s
}

func (s *SelectResolvable[T]) OptionLabelFromValue(fn func(ctx *ctxPage.Field[T], value string) (string, error)) *SelectResolvable[T] {
	s.OptionLabelFromValueCallback = fn
	return s
}

func (s *SelectResolvable[T]) SearchDebounce(debounce string) *SelectResolvable[T] {
	util.SetFieldValue(&s.DebounceMsInt, debounce)
	return s
}

func (s *SelectResolvable[T]) SearchDebounceFn(fn func(ctx *ctxPage.Field[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&s.DebounceMsInt, fn)
	return s
}

func (s *SelectResolvable[T]) Max(max int) *SelectResolvable[T] {
	util.SetFieldValue(&s.MaxCountInt, max)
	return s
}

func (s *SelectResolvable[T]) MaxFn(fn func(ctx *ctxPage.Field[T]) int) *SelectResolvable[T] {
	util.SetFieldValue(&s.MaxCountInt, fn)
	return s
}

func (s *SelectResolvable[T]) Min(min int) *SelectResolvable[T] {
	util.SetFieldValue(&s.MinCountInt, min)
	return s
}

func (s *SelectResolvable[T]) MinFn(fn func(ctx *ctxPage.Field[T]) int) *SelectResolvable[T] {
	util.SetFieldValue(&s.MinCountInt, fn)
	return s
}

func (s *SelectResolvable[T]) Resolve(ctx *ctxPage.Field[T]) field.IFormField {
	if s.NativeBool {
		return bootstrap.MustResolveConcreteWithContext[*SelectResolvable[T], *SelectNativeConcrete, *ctxPage.Field[T]](
			ctx, resolvers.SelectNativeResolver, s,
		)
	} else {
		return bootstrap.MustResolveConcreteWithContext[*SelectResolvable[T], *SelectConcrete, *ctxPage.Field[T]](
			ctx, resolvers.SelectResolver, s,
		)
	}
}

func (i *SelectResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	logger.Debug("copying select")
	copied := &SelectResolvable[T]{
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

func (s *SelectResolvable[T]) reregisterActions() *SelectResolvable[T] {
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
func (r *SelectResolvable[T]) Live() *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, true)
	return r
}

// LiveFn is a callback wrapper for Live
func (r *SelectResolvable[T]) LiveFn(value func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// DebounceMs will apply a millisecond debounce rate to your field to prevent excessive server requests.
func (r *SelectResolvable[T]) DebounceMs(debounce uint) *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceMsFn is a callback wrapper for DebounceMs
func (r *SelectResolvable[T]) DebounceMsFn(debounce func(ctx *ctxPage.Field[T]) uint) *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Label allows you to set a custom label for your field.
func (r *SelectResolvable[T]) Label(label string) *SelectResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *SelectResolvable[T]) LabelFn(label func(ctx *ctxPage.Field[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *SelectResolvable[T]) DefaultValue(value string) *SelectResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, []string{value})
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *SelectResolvable[T]) DefaultValueFn(value func(ctx *ctxPage.Field[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, func(ctx *ctxPage.Field[T]) []string {
		return []string{value(ctx)}
	})
	return r
}

// DefaultArrValue allows you to set a default value for your field. This is for multi-value fields like checkboxes and selects.
func (r *SelectResolvable[T]) DefaultArrValue(value []string) *SelectResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

// DefaultArrValueFn is a callback wrapper for DefaultArrValue
func (r *SelectResolvable[T]) DefaultArrValueFn(value func(ctx *ctxPage.Field[T]) []string) *SelectResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, value)
	return r
}

// Disabled allows you to disable your field. When a field is disabled, users can not interact with it and it will not be submitted with the form.
// If you want to disable users from interacting with a field but still include it as part of the form submission, use the ReadOnly method instead.
func (r *SelectResolvable[T]) Disabled() *SelectResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, true)
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *SelectResolvable[T]) DisabledFn(value func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly allows you to make your field read only. When a field is read only, users can not interact with it but it will be submitted with the form.
// If you want to disable a field and not include it apart of the form submission, use the Disabled method instead.
func (r *SelectResolvable[T]) ReadOnly() *SelectResolvable[T] {
	util.SetFieldValue(&r.ReadOnlyBool, true)
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *SelectResolvable[T]) ReadOnlyFn(value func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *SelectResolvable[T]) ColumnSpanFixed(spans int) *SelectResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *SelectResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxPage.Field[T]) int) *SelectResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxPage.Field[T]) map[string]int {
		return map[string]int{"xs": spans(ctx)}
	})
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *SelectResolvable[T]) ColumnSpan(spans map[string]int) *SelectResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *SelectResolvable[T]) ColumnSpanFn(spans func(ctx *ctxPage.Field[T]) map[string]int) *SelectResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *SelectResolvable[T]) ColumnSpanFull() *SelectResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element.
func (r *SelectResolvable[T]) Attributes(attributes templ.Attributes) *SelectResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *SelectResolvable[T]) AttributesFn(attributes func(ctx *ctxPage.Field[T]) templ.Attributes) *SelectResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeFillArr for using with single value fields like text inputs or switches.
func (r *SelectResolvable[T]) MutateStateBeforeFill(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *SelectResolvable[T] {
	r.MutateStateBeforeFillFn = fieldUtil.LiftFirstString(fn)
	return r
}

// MutateStateBeforeFillArr is a callback that allows you to change your fields value before it is filled from the current request.
func (r *SelectResolvable[T]) MutateStateBeforeFillArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *SelectResolvable[T] {
	r.MutateStateBeforeFillFn = fn
	return r
}

// MutateStateBeforeValidate is a convenience wrapper for MutateStateBeforeValidateArr for using with single value fields like text inputs or switches.
func (r *SelectResolvable[T]) MutateStateBeforeValidate(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *SelectResolvable[T] {
	r.MutateStateBeforeValidateFn = fieldUtil.LiftFirstString(fn)
	return r
}

// MutateStateBeforeValidateArr is a callback that allows you to change your fields value before it is validated.
func (r *SelectResolvable[T]) MutateStateBeforeValidateArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *SelectResolvable[T] {
	r.MutateStateBeforeValidateFn = fn
	return r
}

// AfterStateUpdated is a convenience wrapper for AfterStateUpdatedArr for using with single value fields like text inputs or switches.
func (r *SelectResolvable[T]) AfterStateUpdated(fn func(state string, ctx *ctxPage.Field[T]) (string, error)) *SelectResolvable[T] {
	r.AfterStateUpdatedFn = fieldUtil.LiftFirstString(fn)
	return r
}

// AfterStateUpdatedArr is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field context's ctx.Set() or
// ctx.SetArr() methods will run the updated fields AfterStateUpdated callback. This can chain infinitely (please be cautious).
func (r *SelectResolvable[T]) AfterStateUpdatedArr(fn func(state []string, ctx *ctxPage.Field[T]) ([]string, error)) *SelectResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *SelectResolvable[T]) Inline() *SelectResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *SelectResolvable[T]) InlineFn(value func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *SelectResolvable[T]) Hidden() *SelectResolvable[T] {
	util.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *SelectResolvable[T]) HiddenFn(value func(ctx *ctxPage.Field[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Rules //
// Rules allows you to provide a list of validation rules to run on your field.
func (r *SelectResolvable[T]) Rules(fns ...*rules.Rule) *SelectResolvable[T] {
	r.ValidationRulesArr = fns
	return r
}

func (ir *SelectResolvable[T]) CustomRules(rs ...rules.CustomValidationCallback[T]) *SelectResolvable[T] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.Custom[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}
func (ir *SelectResolvable[T]) CustomArrRules(rs ...rules.CustomArrValidationCallback[T]) *SelectResolvable[T] {
	var customRules []*rules.CustomRule[T]
	for _, r := range rs {
		customRules = append(customRules, rules.CustomArr[T](r))
	}
	ir.CustomValidationRulesArr = customRules
	return ir
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *SelectResolvable[T]) Required() *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

func (r *SelectResolvable[T]) RequiredIf(field, equals string) *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredIf(field, equals))
	return r
}

func (r *SelectResolvable[T]) RequiredWith(fields ...string) *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.RequiredWith(fields))
	return r
}

func (r *SelectResolvable[T]) Filled() *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Filled())
	return r
}

func (r *SelectResolvable[T]) Prohibited() *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

func (r *SelectResolvable[T]) Prohibits(other string) *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

func (ir *SelectResolvable[T]) ArrayContains(needle string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}
func (ir *SelectResolvable[T]) ArrayDoesntContain(needle string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}
func (ir *SelectResolvable[T]) ArrayDistinct() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}
func (ir *SelectResolvable[T]) ArrayMinCount(min int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}
func (ir *SelectResolvable[T]) ArrayMaxCount(max int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}
func (ir *SelectResolvable[T]) ArrayCountBetween(min, max int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

func (ir *SelectResolvable[T]) Accepted() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Accepted())
	return ir
}
func (ir *SelectResolvable[T]) AcceptedIf(field string, equals string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AcceptedIf(field, equals))
	return ir
}
func (ir *SelectResolvable[T]) Boolean() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Boolean())
	return ir
}
func (ir *SelectResolvable[T]) Declined() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Declined())
	return ir
}
func (ir *SelectResolvable[T]) DeclinedIf(field string, equals string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DeclinedIf(field, equals))
	return ir
}

func (ir *SelectResolvable[T]) DateAfter(min time.Time) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfter(min))
	return ir
}
func (ir *SelectResolvable[T]) DateAfterOrEqual(min time.Time) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateAfterOrEqual(min))
	return ir
}
func (ir *SelectResolvable[T]) DateBefore(max time.Time) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBefore(max))
	return ir
}
func (ir *SelectResolvable[T]) DateBeforeOrEqual(max time.Time) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateBeforeOrEqual(max))
	return ir
}
func (ir *SelectResolvable[T]) DateEquals(exact time.Time) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DateEquals(exact))
	return ir
}

func (ir *SelectResolvable[T]) Numeric() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Numeric())
	return ir
}
func (ir *SelectResolvable[T]) Decimals(maxPlaces int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Decimals(maxPlaces))
	return ir
}
func (ir *SelectResolvable[T]) Integer() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Integer())
	return ir
}
func (ir *SelectResolvable[T]) NumberBetween(min, max float64) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NumberBetween(min, max))
	return ir
}
func (ir *SelectResolvable[T]) Digits(length int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Digits(length))
	return ir
}
func (ir *SelectResolvable[T]) EqualsInteger(target int64) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EqualsInteger(target))
	return ir
}
func (ir *SelectResolvable[T]) Equals(target float64, epsilon ...float64) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Equals(target, epsilon...))
	return ir
}
func (ir *SelectResolvable[T]) GreaterThan(target float64) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThan(target))
	return ir
}
func (ir *SelectResolvable[T]) GreaterThanOrEqual(target float64, epsilon ...float64) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.GreaterThanOrEqual(target, epsilon...))
	return ir
}
func (ir *SelectResolvable[T]) LessThan(target float64) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThan(target))
	return ir
}
func (ir *SelectResolvable[T]) LessThanOrEqual(target float64, epsilon ...float64) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LessThanOrEqual(target, epsilon...))
	return ir
}

func (ir *SelectResolvable[T]) Alpha() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}
func (ir *SelectResolvable[T]) AlphaNumeric() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}
func (ir *SelectResolvable[T]) AlphaDash() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}
func (ir *SelectResolvable[T]) Ascii() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}
func (ir *SelectResolvable[T]) DoesntEndWith(suffixes ...string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}
func (ir *SelectResolvable[T]) EndsWith(suffixes ...string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}
func (ir *SelectResolvable[T]) Lowercase() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}
func (ir *SelectResolvable[T]) Uppercase() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}
func (ir *SelectResolvable[T]) Same(other string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}
func (ir *SelectResolvable[T]) StartsWith(prefixes ...string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}
func (ir *SelectResolvable[T]) Email() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Email())
	return ir
}
func (ir *SelectResolvable[T]) In(allowed ...string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}
func (ir *SelectResolvable[T]) IPAddress() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}
func (ir *SelectResolvable[T]) Json() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Json())
	return ir
}

func (ir *SelectResolvable[T]) NoImplicitRules() *SelectResolvable[T] {
	ir.ImplicitRulesBool = false
	return ir
}

// END GENERATED METHODS
