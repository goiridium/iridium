package components

import (
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type SelectResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	SearchableBool               util.Resolvable[*ctxPage.FieldContext[T], bool]
	ScrollableBool               util.Resolvable[*ctxPage.FieldContext[T], bool]
	MultipleBool                 util.Resolvable[*ctxPage.FieldContext[T], bool]
	OptionsArr                   util.Resolvable[*ctxPage.FieldContext[T], collections.IOrderedMap[string, string]]
	GroupedOptionsArr            util.Resolvable[*ctxPage.FieldContext[T], collections.IOrderedMap[string, collections.IOrderedMap[string, string]]]
	NativeBool                   bool
	RemoteSearchDebounceMsInt    util.Resolvable[*ctxPage.FieldContext[T], uint]
	PlaceholderStr               util.Resolvable[*ctxPage.FieldContext[T], string]
	NoResultsStr                 util.Resolvable[*ctxPage.FieldContext[T], string]
	NullableSingleBool           util.Resolvable[*ctxPage.FieldContext[T], bool]
	SearchResultsCallback        func(ctx *context.SelectSearchContext) (collections.IOrderedMap[string, string], error)
	GroupedSearchResultsCallback func(ctx *context.SelectSearchContext) (collections.IOrderedMap[string, map[string]string], error)
	OptionLabelFromValueCallback func(ctx *ctxPage.FieldContext[T], value string) (string, error)
	SearchesRemoteBool           bool
}

func NewSelectResolvable[T core.Model](name string) *SelectResolvable[T] {
	return &SelectResolvable[T]{
		BaseFormFieldResolvable:   field.NewBaseFormFieldResolvable[T](name),
		RemoteSearchDebounceMsInt: util.Resolvable[*ctxPage.FieldContext[T], uint]{StaticValue: 500, IsStatic: true},
		OptionLabelFromValueCallback: func(ctx *ctxPage.FieldContext[T], value string) (string, error) {
			return value, nil
		},
		OptionsArr:        util.Resolvable[*ctxPage.FieldContext[T], collections.IOrderedMap[string, string]]{StaticValue: collections.NewOrderedMap[string, string](), IsStatic: true},
		GroupedOptionsArr: util.Resolvable[*ctxPage.FieldContext[T], collections.IOrderedMap[string, collections.IOrderedMap[string, string]]]{StaticValue: collections.NewOrderedMap[string, collections.IOrderedMap[string, string]](), IsStatic: true},
		PlaceholderStr:    util.Resolvable[*ctxPage.FieldContext[T], string]{StaticValue: "Please make your selection...", IsStatic: true},
		NoResultsStr:      util.Resolvable[*ctxPage.FieldContext[T], string]{StaticValue: "No results found", IsStatic: true},
	}
}

// Local

func (s *SelectResolvable[T]) Placeholder(placeholder string) *SelectResolvable[T] {
	util.SetFieldValue(&s.PlaceholderStr, placeholder)
	return s
}

func (s *SelectResolvable[T]) PlaceholderFn(fn func(ctx *ctxPage.FieldContext[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&s.PlaceholderStr, fn)
	return s
}

func (s *SelectResolvable[T]) NoResults(noResults string) *SelectResolvable[T] {
	util.SetFieldValue(&s.NoResultsStr, noResults)
	return s
}

func (s *SelectResolvable[T]) NoResultsFn(fn func(ctx *ctxPage.FieldContext[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&s.NoResultsStr, fn)
	return s
}

func (s *SelectResolvable[T]) Nullable() *SelectResolvable[T] {
	util.SetFieldValue(&s.NullableSingleBool, true)
	return s
}

func (s *SelectResolvable[T]) NullableFn(fn func(ctx *ctxPage.FieldContext[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&s.NullableSingleBool, fn)
	return s
}

func (s *SelectResolvable[T]) Searchable() *SelectResolvable[T] {
	util.SetFieldValue(&s.SearchableBool, true)
	return s
}

func (s *SelectResolvable[T]) SearchableFn(fn func(ctx *ctxPage.FieldContext[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&s.SearchableBool, fn)
	return s
}

func (s *SelectResolvable[T]) Scrollable() *SelectResolvable[T] {
	util.SetFieldValue(&s.ScrollableBool, true)
	return s
}

func (s *SelectResolvable[T]) ScrollableFn(fn func(ctx *ctxPage.FieldContext[T]) bool) *SelectResolvable[T] {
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

func (s *SelectResolvable[T]) MultipleFn(fn func(ctx *ctxPage.FieldContext[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&s.MultipleBool, fn)
	return s
}

func (s *SelectResolvable[T]) RemoteSearchDebounceMs(debounce uint) *SelectResolvable[T] {
	util.SetFieldValue(&s.RemoteSearchDebounceMsInt, debounce)
	return s
}

func (s *SelectResolvable[T]) RemoteSearchDebounceMsFn(fn func(ctx *ctxPage.FieldContext[T]) uint) *SelectResolvable[T] {
	util.SetFieldValue(&s.RemoteSearchDebounceMsInt, fn)
	return s
}

// No Grouping

func (s *SelectResolvable[T]) Options(options []collections.Pair[string, string]) *SelectResolvable[T] {
	col := collections.NewOrderedMapFromPairs(options)
	util.SetFieldValue(&s.OptionsArr, col)
	return s
}

func (s *SelectResolvable[T]) OptionsFn(fn func(ctx *ctxPage.FieldContext[T]) []collections.Pair[string, string]) *SelectResolvable[T] {
	util.SetFieldValue(&s.OptionsArr, func(ctx *ctxPage.FieldContext[T]) collections.IOrderedMap[string, string] {
		return collections.NewOrderedMapFromPairs(fn(ctx))
	})
	return s
}

func (s *SelectResolvable[T]) OptionsRandom(options map[string]string) *SelectResolvable[T] {
	util.SetFieldValue(&s.OptionsArr, collections.NewUnorderedMap(options))
	return s
}

func (s *SelectResolvable[T]) OptionsRandomFn(fn func(ctx *ctxPage.FieldContext[T]) map[string]string) *SelectResolvable[T] {
	util.SetFieldValue(
		&s.OptionsArr, func(ctx *ctxPage.FieldContext[T]) collections.IOrderedMap[string, string] {
			return collections.NewUnorderedMap(fn(ctx))
		},
	)
	return s
}

func (s *SelectResolvable[T]) SearchResultsUsing(fn func(ctx *context.SelectSearchContext) (collections.IOrderedMap[string, string], error)) *SelectResolvable[T] {
	s.SearchesRemoteBool = true
	// TODO - I am sure there are better ways than jumping off the nested actions for a nested route that returns content. This seems sloppy.
	s.Actionable.Register(
		"search/"+s.Name,
		func(route string, mux wrapper.IMux) {
			s.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*SelectResolvable[T], *context.SelectSearchContext](
				route,
				func(ctx *context.SelectSearchContext) {
					comp, err := bootstrap.ResolveComponentFromResolvableWithContext[*SelectResolvable[T], collections.IOrderedMap[string, string], *context.SelectSearchContext](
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

func (s *SelectResolvable[T]) OptionLabelFromValue(fn func(ctx *ctxPage.FieldContext[T], value string) (string, error)) *SelectResolvable[T] {
	s.OptionLabelFromValueCallback = fn
	return s
}

func (s *SelectResolvable[T]) SearchDebounce(debounce string) *SelectResolvable[T] {
	util.SetFieldValue(&s.DebounceMsInt, debounce)
	return s
}

func (s *SelectResolvable[T]) SearchDebounceFn(fn func(ctx *ctxPage.FieldContext[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&s.DebounceMsInt, fn)
	return s
}

func (s *SelectResolvable[T]) Resolve(ctx *ctxPage.FieldContext[T]) field.IFormField {
	if s.NativeBool {
		return bootstrap.MustResolveConcreteWithContext[*SelectResolvable[T], *SelectNativeConcrete, *ctxPage.FieldContext[T]](
			ctx, resolvers.SelectNativeResolver, s,
		)
	} else {
		return bootstrap.MustResolveConcreteWithContext[*SelectResolvable[T], *SelectConcrete, *ctxPage.FieldContext[T]](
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
func (r *SelectResolvable[T]) LiveFn(value func(ctx *ctxPage.FieldContext[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// Debounce will apply a debounce rate to your field to prevent excessive server requests.
func (r *SelectResolvable[T]) Debounce(debounce uint) *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// DebounceFn is a callback wrapper for Debounce
func (r *SelectResolvable[T]) DebounceFn(debounce func(ctx *ctxPage.FieldContext[T]) uint) *SelectResolvable[T] {
	util.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, debounce)
	return r
}

// Required is an alias for the Required Rule (RuleRequired). This will make your field required and mark it with a red asterisk.
func (r *SelectResolvable[T]) Required() *SelectResolvable[T] {
	r.RequiredBool = util.Resolvable[*ctxPage.FieldContext[T], bool]{StaticValue: true, IsStatic: true}
	r.ValidationRulesFn = append(r.ValidationRulesFn, rules.Required[T]())
	return r
}

// Rules allows you to provide a list of validation rules to run on your field.
func (r *SelectResolvable[T]) Rules(fns ...rules.ValidationCallback[T]) *SelectResolvable[T] {
	r.ValidationRulesFn = fns
	return r
}

// Label allows you to set a custom label for your field.
func (r *SelectResolvable[T]) Label(label string) *SelectResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *SelectResolvable[T]) LabelFn(label func(ctx *ctxPage.FieldContext[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&r.LabelStr, label)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *SelectResolvable[T]) DefaultValue(value string) *SelectResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, []string{value})
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *SelectResolvable[T]) DefaultValueFn(value func(ctx *ctxPage.FieldContext[T]) string) *SelectResolvable[T] {
	util.SetFieldValue(&r.DefaultValueArr, func(ctx *ctxPage.FieldContext[T]) []string {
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
func (r *SelectResolvable[T]) DefaultArrValueFn(value func(ctx *ctxPage.FieldContext[T]) []string) *SelectResolvable[T] {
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
func (r *SelectResolvable[T]) DisabledFn(value func(ctx *ctxPage.FieldContext[T]) bool) *SelectResolvable[T] {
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
func (r *SelectResolvable[T]) ReadOnlyFn(value func(ctx *ctxPage.FieldContext[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *SelectResolvable[T]) ColumnSpanFixed(spans int) *SelectResolvable[T] {
	util.SetFieldValue(&r.ColumnSpanMap, map[string]int{"xs": spans})
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *SelectResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxPage.FieldContext[T]) int) *SelectResolvable[T] {
	util.SetFieldValue(&i.ColumnSpanMap, func(ctx *ctxPage.FieldContext[T]) map[string]int {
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
func (r *SelectResolvable[T]) ColumnSpanFn(spans func(ctx *ctxPage.FieldContext[T]) map[string]int) *SelectResolvable[T] {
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
func (r *SelectResolvable[T]) AttributesFn(attributes func(ctx *ctxPage.FieldContext[T]) templ.Attributes) *SelectResolvable[T] {
	util.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// MutateStateBeforeFill is a callback that allows you to change your fields value before it is filled from the current request.
func (r *SelectResolvable[T]) MutateStateBeforeFill(fn func(state []string, ctx *ctxPage.FieldContext[T]) ([]string, error)) *SelectResolvable[T] {
	r.MutateStateBeforeFillFn = fn
	return r
}

// MutateStateBeforeValidate is a callback that allows you to change your fields value before it is validated.
func (r *SelectResolvable[T]) MutateStateBeforeValidate(fn func(state []string, ctx *ctxPage.FieldContext[T]) ([]string, error)) *SelectResolvable[T] {
	r.MutateStateBeforeValidateFn = fn
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field context's ctx.Set() or
// ctx.SetArr() methods will run the updated fields AfterStateUpdated callback. This can chain infinitely (please be cautious).
func (r *SelectResolvable[T]) AfterStateUpdated(fn func(state []string, ctx *ctxPage.FieldContext[T]) ([]string, error)) *SelectResolvable[T] {
	r.AfterStateUpdatedFn = fn
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *SelectResolvable[T]) Inline() *SelectResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, true)
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *SelectResolvable[T]) InlineFn(value func(ctx *ctxPage.FieldContext[T]) bool) *SelectResolvable[T] {
	util.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// END GENERATED METHODS
