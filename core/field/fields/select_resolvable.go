package fields

import (
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/types"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	"github.com/goiridium/iridium/network/wrapper"
)

type SelectResolvable[T core.Model] struct {
	*field.BaseFormFieldResolvable[T]
	*bfield.SelectBlockResolvable[*ctxform.Field[T]]
}

func NewSelect[T core.Model](name string) *SelectResolvable[T] {
	registerSelectResolvers[T]()
	sr := &SelectResolvable[T]{
		BaseFormFieldResolvable: field.NewBaseFormFieldResolvable[T](name),
		SelectBlockResolvable:   bfield.NewSelectBlockResolvable[*ctxform.Field[T]](),
	}
	return sr
}

// Placeholder sets the greyed-out hint text shown when no option is
// selected.  Empty string falls back to the framework's default
// ("Select an option").
func (s *SelectResolvable[T]) Placeholder(placeholder string) *SelectResolvable[T] {
	tools.SetFieldValue(&s.PlaceholderStr, placeholder)
	return s
}

// PlaceholderFn is a callback alias of Placeholder.
func (s *SelectResolvable[T]) PlaceholderFn(fn func(ctx *ctxform.Field[T]) (string, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.PlaceholderStr, fn)
	return s
}

// NoResults customizes the message shown inside the dropdown when a
// search yields zero hits.  Defaults to a translated "No results
// found."
func (s *SelectResolvable[T]) NoResults(noResults string) *SelectResolvable[T] {
	tools.SetFieldValue(&s.NoResultsStr, noResults)
	return s
}

// NoResultsFn is the per-request variant of NoResults.
func (s *SelectResolvable[T]) NoResultsFn(fn func(ctx *ctxform.Field[T]) (string, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.NoResultsStr, fn)
	return s
}

// Nullable lets a select be cleared back to no value. For a multiple select it
// also lowers the implicit minimum selection count from one to zero.
func (s *SelectResolvable[T]) Nullable(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&s.NullableSingleBool, len(on) == 0 || on[0])
	return s
}

// NullableFn is the per-request variant of Nullable.
func (s *SelectResolvable[T]) NullableFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.NullableSingleBool, fn)
	return s
}

// Searchable adds a search input at the top of the dropdown that
// filters the visible options client-side (or via SearchResultsUsing if
// set, which adds it on its own).
func (s *SelectResolvable[T]) Searchable(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&s.SearchableBool, len(on) == 0 || on[0])
	return s
}

// SearchableFn is the per-request variant of Searchable.
func (s *SelectResolvable[T]) SearchableFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.SearchableBool, fn)
	return s
}

// Scrollable caps the dropdown's height and adds a scrollbar instead
// of letting it grow to fit every option. It is the default; NoScroll lets
// the dropdown grow to fit every option instead.
func (s *SelectResolvable[T]) Scrollable(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&s.ScrollableBool, len(on) == 0 || on[0])
	return s
}

// NoScroll lets the dropdown grow to fit every option instead of scrolling.
func (s *SelectResolvable[T]) NoScroll(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&s.ScrollableBool, len(on) > 0 && !on[0])
	return s
}

// ScrollableFn is the per-request variant of Scrollable.
func (s *SelectResolvable[T]) ScrollableFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.ScrollableBool, fn)
	return s
}

// SingleLine keeps a multiple select one line tall: its selected badges stay
// on one row that scrolls sideways, as the table's active filters do, instead
// of wrapping onto new lines. A single select is always one line.
func (s *SelectResolvable[T]) SingleLine(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&s.SingleLineBool, len(on) == 0 || on[0])
	return s
}

// SingleLineFn is the per-request variant of SingleLine.
func (s *SelectResolvable[T]) SingleLineFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.SingleLineBool, fn)
	return s
}

// Multiple turns the select into a multi-select. An As callback
// (AfterStateUpdatedAs, DefaultValueAs, or ctx.GetAs) that takes a []string sees
// every selection.
func (s *SelectResolvable[T]) Multiple() *SelectResolvable[T] {
	tools.SetFieldValue(&s.MultipleBool, true)
	s.FieldNode().HoldsMany()
	return s
}

// MultipleFn is the per-request variant of Multiple: the select takes several
// values while fn returns true. An As callback that takes a []string sees
// every selection either way.
func (s *SelectResolvable[T]) MultipleFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.MultipleBool, fn)
	s.FieldNode().HoldsMany()
	return s
}

// NormalizeStateForModel removes the hidden input's empty no-selection marker.
func (s *SelectResolvable[T]) NormalizeStateForModel(state []string, ctx *ctxform.Field[T]) ([]string, error) {
	if s.MultipleBool.Get(ctx) && len(state) == 1 && state[0] == "" {
		return nil, nil
	}
	return state, nil
}

// RemoteSearchDebounce waits d after the user stops typing before a remote
// search runs.
func (s *SelectResolvable[T]) RemoteSearchDebounce(d time.Duration) *SelectResolvable[T] {
	tools.SetFieldValue(&s.RemoteSearchDebounceMsInt, uint(max(tools.Milliseconds(d), 0)))
	return s
}

// RemoteSearchDebounceFn is a callback wrapper for RemoteSearchDebounce.
func (s *SelectResolvable[T]) RemoteSearchDebounceFn(fn func(ctx *ctxform.Field[T]) (time.Duration, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.RemoteSearchDebounceMsInt, func(ctx *ctxform.Field[T]) (uint, error) {
		d, err := fn(ctx)
		return uint(max(tools.Milliseconds(d), 0)), err
	})
	return s
}

// Options sets the dropdown's options to an explicitly-ordered list of
// (value, label) pairs.
func (s *SelectResolvable[T]) Options(options []collections.Pair[string, string]) *SelectResolvable[T] {
	col := collections.NewOrderedMapFromPairs(options)
	tools.SetFieldValue(&s.OptionsArr, col)
	return s
}

// OptionsFn is a callback alias for Options
func (s *SelectResolvable[T]) OptionsFn(fn func(ctx *ctxform.Field[T]) ([]collections.Pair[string, string], error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.OptionsArr, func(ctx *ctxform.Field[T]) (collections.IOrderedMap[string, string], error) {
		pairs, err := fn(ctx)
		if err != nil {
			return nil, err
		}
		return collections.NewOrderedMapFromPairs(pairs), nil
	})
	return s
}

// OptionsUnordered accepts a traditional go map[string]string for options with no guarantee of ordering.
func (s *SelectResolvable[T]) OptionsUnordered(options map[string]string) *SelectResolvable[T] {
	tools.SetFieldValue(&s.OptionsArr, collections.NewUnorderedMap(options))
	return s
}

// OptionsUnorderedFn is the per-request variant of OptionsUnordered.
func (s *SelectResolvable[T]) OptionsUnorderedFn(fn func(ctx *ctxform.Field[T]) (map[string]string, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.OptionsArr, func(ctx *ctxform.Field[T]) (collections.IOrderedMap[string, string], error) {
		options, err := fn(ctx)
		if err != nil {
			return nil, err
		}
		return collections.NewUnorderedMap(options), nil
	})
	return s
}

// DisabledOptions keeps the supplied option keys visible while preventing them
// from being selected. The keys must also be present in Options.
func (s *SelectResolvable[T]) DisabledOptions(keys []string) *SelectResolvable[T] {
	tools.SetFieldValue(&s.DisabledOptionKeysArr, keys)
	return s
}

// DisabledOptionsFn resolves disabled option keys for the current request.
func (s *SelectResolvable[T]) DisabledOptionsFn(fn func(ctx *ctxform.Field[T]) ([]string, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.DisabledOptionKeysArr, fn)
	return s
}

// SearchResultsUsingUnordered makes the select search options on the server:
// a search returns the options whose label contains the search text, ignoring
// case, in no particular order. An empty search returns them all.
func (s *SelectResolvable[T]) SearchResultsUsingUnordered(options map[string]string) *SelectResolvable[T] {
	s.SearchResultsUsing(func(ctx *ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
		search := strings.ToLower(strings.TrimSpace(ctx.Search))
		if search == "" {
			return collections.PairsFromMapUnordered(options), nil
		}
		matches := make(map[string]string)
		for key, label := range options {
			if strings.Contains(strings.ToLower(label), search) {
				matches[key] = label
			}
		}
		return collections.PairsFromMapUnordered(matches), nil
	})
	return s
}

// SearchResultsUsing makes the select search on the server as the user types,
// in the search box it adds; Searchable(false) leaves the box out. The results
// for an empty search are the options every request starts from.
// A submitted key outside them is accepted only when OptionLabelFromValue
// knows it or ValidateKey accepts it; otherwise the field fails validation.
func (s *SelectResolvable[T]) SearchResultsUsing(fn func(ctx *ctxform.SelectSearch) ([]collections.Pair[string, string], error)) *SelectResolvable[T] {
	if !s.SearchableBool.IsSet() {
		s.Searchable()
	}
	s.SearchesRemoteBool = true
	s.SearchResultsCallback = func(ctx *ctxform.SelectSearch) (collections.IOrderedMap[string, string], error) {
		pairs, err := fn(ctx)
		if err != nil {
			return nil, err
		}
		return collections.NewOrderedMapFromPairs(pairs), nil
	}
	s.registerSearchRoute()
	return s
}

// registerSearchRoute registers the route the select's remote search calls,
// on this resolvable's own actions.
func (s *SelectResolvable[T]) registerSearchRoute() {
	// I am sure there are better ways than jumping off the nested actions for a nested route that returns content. Possible improvment for the future.
	s.Actionable.Register(
		"search/"+s.Name,
		func(route string, mux wrapper.IMux) {
			logger.Debug("Registering search callback route as %s", route)
			s.ActionRouting.SlugStr = route
			registry.RegisterAction[*SelectResolvable[T], *ctxform.SelectSearch](
				route,
				func(ctx *ctxform.SelectSearch) error {
					// A select in a form searches through the form's search
					// route, which checks the field against the form's
					// checkpoint first. This route answers only a select
					// outside a form.
					if s.FieldNode().SlugResolver != nil {
						http.NotFound(ctx.Writer, ctx.Request)
						return nil
					}
					comp, err := registry.ResolveComponentFromResolvableWithContext[*SelectResolvable[T], collections.IOrderedMap[string, string], *ctxform.SelectSearch](
						ctx, resolvers.SelectSearchResolver, viewname.SelectSearch, s,
					)
					if err != nil {
						return err
					}
					return comp.Render(ctx.Request.Context(), ctx.Writer)
				},
				s,
				mux,
			)
		},
	)
}

// ServeRemoteSearch answers a remote search with the options the search
// callback returns for the request's q value. The form's search route calls
// it once the select is known to be visible and editable for the request.
func (s *SelectResolvable[T]) ServeRemoteSearch(w http.ResponseWriter, r *http.Request) error {
	search, err := selectSearchValue(r)
	if err != nil {
		return err
	}
	ctx := &ctxform.SelectSearch{Context: ctxbase.NewContext(r, w), Search: search}
	comp, err := registry.ResolveComponentFromResolvableWithContext[*SelectResolvable[T], collections.IOrderedMap[string, string], *ctxform.SelectSearch](
		ctx, resolvers.SelectSearchResolver, viewname.SelectSearch, s,
	)
	if err != nil {
		return err
	}
	return callbackerr.Render(r.Context(), w, comp)
}

// ValidateKey decides which keys a remote-search select accepts, for apps
// that cannot look a key up with OptionLabelFromValue. Without either, only
// keys among the first search results are accepted.
func (s *SelectResolvable[T]) ValidateKey(fn func(ctx *ctxform.Field[T], value string) bool) *SelectResolvable[T] {
	s.HasCustomKeyValidation = true
	s.CustomValidationRulesArr = append(s.CustomValidationRulesArr, &rules.CustomRule[T]{
		ValueValidationCallback: func(ctx *ctxform.Field[T], value []string) error {
			for _, x := range value {
				if x == "" {
					continue
				}
				if !fn(ctx, x) {
					return rules.NewValidationError(rules.Message(ctx, "validation.general"))
				}
			}
			return nil
		},
	})
	return s
}

// Grouping

// Native renders the browser's own select instead of Iridium's, which drops the
// select's actions. Native(false) keeps Iridium's select.
func (s *SelectResolvable[T]) Native(on ...bool) *SelectResolvable[T] {
	if len(on) > 0 && !on[0] {
		s.NativeBool = false
		return s
	}
	s.Actionable.ClearActions()
	s.NativeBool = true
	return s
}

// OptionLabelFromValue looks up the label of a key that is not among the
// loaded options, such as a stored value beyond a remote search's first
// results. Return an error for a key the current user may not pick: a
// remote-search select only accepts keys its results or this lookup know.
func (s *SelectResolvable[T]) OptionLabelFromValue(fn func(ctx *ctxform.Field[T], value string) (string, error)) *SelectResolvable[T] {
	s.OptionLabelFromValueCallback = fn
	return s
}

func (s *SelectResolvable[T]) Max(max int) *SelectResolvable[T] {
	tools.SetFieldValue(&s.MaxCountInt, max)
	return s
}

func (s *SelectResolvable[T]) MaxFn(fn func(ctx *ctxform.Field[T]) (int, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.MaxCountInt, fn)
	return s
}

func (s *SelectResolvable[T]) Min(min int) *SelectResolvable[T] {
	tools.SetFieldValue(&s.MinCountInt, min)
	return s
}

func (s *SelectResolvable[T]) MinFn(fn func(ctx *ctxform.Field[T]) (int, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.MinCountInt, fn)
	return s
}

// ArrayCountBetween fails if the number of selected items is outside [min, max].
// It also sets Min and Max so the dropdown cannot offer a selection the server
// would reject; the server rule remains authoritative.
func (s *SelectResolvable[T]) ArrayCountBetween(min, max int) *SelectResolvable[T] {
	tools.SetFieldValue(&s.MinCountInt, min)
	tools.SetFieldValue(&s.MaxCountInt, max)
	s.ValidationRulesArr = append(s.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return s
}

// ArrayCountBetweenFn is the dynamic variant of ArrayCountBetween; resolves min
// and max per request. When fn reports run=false the selection is unbounded.
func (s *SelectResolvable[T]) ArrayCountBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max int, run bool, err error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.MinCountInt, func(ctx *ctxform.Field[T]) (int, error) {
		low, _, run, err := fn(ctx)
		if err != nil || !run {
			return 0, err
		}
		return low, nil
	})
	tools.SetFieldValue(&s.MaxCountInt, func(ctx *ctxform.Field[T]) (int, error) {
		_, high, run, err := fn(ctx)
		if err != nil || !run {
			return 0, err
		}
		return high, nil
	})
	s.ValidationRulesArr = append(s.ValidationRulesArr, rules.ArrayCountBetweenFn(field.AdaptRuleArgs3[T, int, int]("ArrayCountBetweenFn", fn)))
	return s
}

func (s *SelectResolvable[T]) PrefixIcon(i *icon.Icon) *SelectResolvable[T] {
	tools.SetFieldValue(&s.PrefixIconObj, i)
	return s
}

func (s *SelectResolvable[T]) PrefixIconFn(fn func(ctx *ctxform.Field[T]) (*icon.Icon, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.PrefixIconObj, fn)
	return s
}

func (s *SelectResolvable[T]) PostfixIcon(i *icon.Icon) *SelectResolvable[T] {
	tools.SetFieldValue(&s.PostfixIconObj, i)
	return s
}

func (s *SelectResolvable[T]) PostfixIconFn(fn func(ctx *ctxform.Field[T]) (*icon.Icon, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&s.PostfixIconObj, fn)
	return s
}

func cloneSelectResolvable[T core.Model](s *SelectResolvable[T]) *SelectResolvable[T] {
	clone := &SelectResolvable[T]{
		BaseFormFieldResolvable: s.BaseFormFieldResolvable.Copy(),
		SelectBlockResolvable:   s.SelectBlockResolvable.Clone(),
	}
	// The clone starts with no actions of its own, and the form registers the
	// routes of the field in its schema: the clone. A remote search set up
	// before the clone (SearchResultsUsing(...).Multiple()) needs its route
	// again, or the search URL the select renders answers 404.
	if clone.SearchesRemoteBool && clone.SearchResultsCallback != nil {
		clone.registerSearchRoute()
	}
	return clone
}

func (s *SelectResolvable[T]) Resolve(ctx *ctxform.Field[T]) field.IField {
	if s.NativeBool {
		return registry.MustResolveConcreteWithContext[*SelectResolvable[T], *SelectNativeConcrete, *ctxform.Field[T]](
			ctx, resolvers.SelectNativeResolver, s,
		)
	} else {
		return registry.MustResolveConcreteWithContext[*SelectResolvable[T], *SelectConcrete, *ctxform.Field[T]](
			ctx, resolvers.SelectResolver, s,
		)
	}
}

func (i *SelectResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	copied := &SelectResolvable[T]{
		BaseFormFieldResolvable: i.BaseFormFieldResolvable.Copy(),
		SelectBlockResolvable:   i.SelectBlockResolvable.Clone(),
	}
	return copied
}

// Attributes allows you to provide custom attributes applied inline to your field's <input/> element. On a Live
// field they win over the live attributes Iridium adds (hx-trigger, say), so you can change how it refreshes. A
// class joins the element's own classes. On Iridium's own select (without Native) the input that holds the value is
// hidden, so a class goes on the control people see instead, and the other attributes stay on the hidden input.
func (r *SelectResolvable[T]) Attributes(attributes templ.Attributes) *SelectResolvable[T] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

func (r *SelectResolvable[T]) Relationship(relation field.Relationship) *SelectResolvable[T] {
	r.RelationshipObj = relation
	return r
}

// Live make changes to this field trigger a server request to run your field's validation and AfterStateUpdated functions.
func (r *SelectResolvable[T]) Live(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, len(on) == 0 || on[0])
	return r
}

// LiveFn is a callback wrapper for Live
func (r *SelectResolvable[T]) LiveFn(value func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	return r
}

// LiveOnBlur makes this field live, as Live does, but a text field sends its change once, when the user leaves it,
// instead of while they type. A toggle, select or picker sends each change as it is made either way.
// LiveOnBlur(false) makes the field not live, as LiveOnBlurFn does when it returns false.
func (r *SelectResolvable[T]) LiveOnBlur(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, len(on) == 0 || on[0])
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, len(on) == 0 || on[0])
	return r
}

// LiveOnBlurFn is a callback wrapper for LiveOnBlur: the field is live on blur when it returns true, and not live
// otherwise.
func (r *SelectResolvable[T]) LiveOnBlurFn(value func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveBool, value)
	tools.SetFieldValue(&r.BaseFormFieldResolvable.LiveOnBlurBool, value)
	return r
}

// Broadcast emits client-side field-change events for this field.
func (r *SelectResolvable[T]) Broadcast(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&r.BroadcastBool, len(on) == 0 || on[0])
	return r
}

// BroadcastFn is a callback wrapper for Broadcast.
func (r *SelectResolvable[T]) BroadcastFn(value func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.BroadcastBool, value)
	return r
}

// Debounce waits d after the last change before a Live field sends it, so a text field doesn't send a request
// per keystroke.
func (r *SelectResolvable[T]) Debounce(d time.Duration) *SelectResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, uint(max(tools.Milliseconds(d), 0)))
	return r
}

// DebounceFn is a callback wrapper for Debounce
func (r *SelectResolvable[T]) DebounceFn(fn func(ctx *ctxform.Field[T]) (time.Duration, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.DebounceMsInt, func(ctx *ctxform.Field[T]) (uint, error) {
		d, err := fn(ctx)
		return uint(max(tools.Milliseconds(d), 0)), err
	})
	return r
}

// Label sets the field's label. Without one, the label is the field's name in
// words: "First name" for FirstName, "City" for Address.City.
func (r *SelectResolvable[T]) Label(label string) *SelectResolvable[T] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// LabelFn is a callback wrapper for Label
func (r *SelectResolvable[T]) LabelFn(label func(ctx *ctxform.Field[T]) (string, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.LabelStr, label)
	return r
}

// Tooltip is a method to set the tooltip for a particular field
func (r *SelectResolvable[T]) Tooltip(tip string) *SelectResolvable[T] {
	tools.SetFieldValue(&r.TooltipStr, tip)
	return r
}

// TooltipFn is a callback alias for Tooltip
func (r *SelectResolvable[T]) TooltipFn(fn func(ctx *ctxform.Field[T]) (string, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.TooltipStr, fn)
	return r
}

// Description is a method to set the description for a particular field
func (r *SelectResolvable[T]) Description(description string) *SelectResolvable[T] {
	tools.SetFieldValue(&r.DescriptionStr, description)
	return r
}

// DescriptionFn is a callback alias for Description
func (r *SelectResolvable[T]) DescriptionFn(fn func(ctx *ctxform.Field[T]) (string, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.DescriptionStr, fn)
	return r
}

// HideRequired hides the required indicator without changing validation.
func (r *SelectResolvable[T]) HideRequired(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&r.HideRequiredBool, len(on) == 0 || on[0])
	return r
}

// HideRequiredFn is a callback wrapper for HideRequired.
func (r *SelectResolvable[T]) HideRequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.HideRequiredBool, fn)
	return r
}

// DefaultValue allows you to set a default value for your field.
func (r *SelectResolvable[T]) DefaultValue(value string) *SelectResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "DefaultValue")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(func(ctx *ctxform.Field[T]) (string, error) {
		return value, nil
	}))
	return r
}

// DefaultValueAs is DefaultValue for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *SelectResolvable[T]) DefaultValueAs[S types.Value](value S) *SelectResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "DefaultValueAs")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(func(ctx *ctxform.Field[T]) (S, error) {
		return value, nil
	}))
	return r
}

// DefaultValueFn is a callback wrapper for DefaultValue
func (r *SelectResolvable[T]) DefaultValueFn(fn func(ctx *ctxform.Field[T]) (string, error)) *SelectResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "DefaultValueFn")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(fn))
	return r
}

// DefaultValueFnAs is DefaultValueFn for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *SelectResolvable[T]) DefaultValueFnAs[S types.Value](fn func(ctx *ctxform.Field[T]) (S, error)) *SelectResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "DefaultValueFnAs")
	tools.SetFieldValue(&r.DefaultValueArr, fieldutil.DefaultValueFnTypeConverter(fn))
	return r
}

// Disabled allows you to disable your field. Disabled fields still travel with
// the form state during HTMX requests, but they skip validation and are not
// dehydrated into the model.
func (r *SelectResolvable[T]) Disabled(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&r.DisabledBool, len(on) == 0 || on[0])
	return r
}

// DisabledFn is a callback wrapper for Disabled
func (r *SelectResolvable[T]) DisabledFn(value func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.DisabledBool, value)
	return r
}

// ReadOnly keeps the field in the form state while preventing normal browser
// edits. Readonly fields skip validation and only update the model when
// Dehydrated is also enabled.
func (r *SelectResolvable[T]) ReadOnly(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&r.ReadOnlyBool, len(on) == 0 || on[0])
	return r
}

// ReadOnlyFn is a callback wrapper for ReadOnly
func (r *SelectResolvable[T]) ReadOnlyFn(value func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.ReadOnlyBool, value)
	return r
}

// Dehydrated allows a readonly field to write its current form-state value
// back into the model. Its rules still run while it is read-only, since that
// value is saved.
func (r *SelectResolvable[T]) Dehydrated(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&r.DehydratedBool, len(on) == 0 || on[0])
	return r
}

// DehydratedFn is a callback wrapper for Dehydrated.
func (r *SelectResolvable[T]) DehydratedFn(value func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.DehydratedBool, value)
	return r
}

// ColumnSpanFixed allows you to set a fixed column span for your field independent of the screen size.
func (r *SelectResolvable[T]) ColumnSpanFixed(spans int) *SelectResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldutil.ColumnSpanFixed(spans))
	return r
}

// ColumnSpanFixedFn is a callback wrapper for ColumnSpanFixed
func (i *SelectResolvable[T]) ColumnSpanFixedFn(spans func(ctx *ctxform.Field[T]) (int, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&i.ColumnSpanMap, tools.MapFn(spans, fieldutil.ColumnSpanFixed))
	return i
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (r *SelectResolvable[T]) ColumnSpan(spans map[string]int) *SelectResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (r *SelectResolvable[T]) ColumnSpanFn(spans func(ctx *ctxform.Field[T]) (map[string]int, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, spans)
	return r
}

// ColumnSpanFull will set this field's column span to the maximum allowed by the surrounding grid / form.
func (r *SelectResolvable[T]) ColumnSpanFull(on ...bool) *SelectResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.ColumnSpanMap, map[string]int(nil))
		return r
	}
	tools.SetFieldValue(&r.ColumnSpanMap, map[string]int{})
	return r
}

// ColumnSpanFullFn is a callback wrapper for ColumnSpanFull: the field spans the whole grid when it returns true, and
// one column otherwise.
func (r *SelectResolvable[T]) ColumnSpanFullFn(full func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.ColumnSpanMap, fieldutil.ColumnSpanFullWhen(full))
	return r
}

// AttributesFn is a callback wrapper for Attributes
func (r *SelectResolvable[T]) AttributesFn(attributes func(ctx *ctxform.Field[T]) (templ.Attributes, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.AttributesMap, attributes)
	return r
}

// FormatStateUsing formats this field's rendered state each time it resolves.
// It is presentation-only and does not mutate the form's submitted data.
func (r *SelectResolvable[T]) FormatStateUsing(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *SelectResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "FormatStateUsing")
	r.FormatStateUsingFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// FormatStateUsingAs is FormatStateUsing for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *SelectResolvable[T]) FormatStateUsingAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *SelectResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "FormatStateUsingAs")
	r.FormatStateUsingFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeFill allows you to modify the field's state on initial form load.
func (r *SelectResolvable[T]) MutateStateBeforeFill(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *SelectResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "MutateStateBeforeFill")
	r.MutateStateBeforeFillFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeFillAs is MutateStateBeforeFill for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *SelectResolvable[T]) MutateStateBeforeFillAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *SelectResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "MutateStateBeforeFillAs")
	r.MutateStateBeforeFillFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidation allows you to modify the field's state prior to running validation Rules.
func (r *SelectResolvable[T]) MutateStateBeforeValidation(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *SelectResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "MutateStateBeforeValidation")
	r.MutateStateBeforeValidateFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// MutateStateBeforeValidationAs is MutateStateBeforeValidation for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *SelectResolvable[T]) MutateStateBeforeValidationAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *SelectResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "MutateStateBeforeValidationAs")
	r.MutateStateBeforeValidateFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdated is a callback that runs after the field's state has been updated. This will run directly if a user
// changes the field value if you applied the Live callback. Updating another field's value using the field 'Set'
// method will run the updated fields AfterStateUpdated callback, but not its rules: they run when the form is
// validated.
func (r *SelectResolvable[T]) AfterStateUpdated(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *SelectResolvable[T] {
	field.NoteStateType[T, string](r.FieldNode(), "AfterStateUpdated")
	r.AfterStateUpdatedFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// AfterStateUpdatedAs is AfterStateUpdated for a state read as another type S, which the argument names: a
// number on an Integer() input, a []string on a Multiple() field. A form's
// Schema refuses a type the field can't hold.
func (r *SelectResolvable[T]) AfterStateUpdatedAs[S types.Value](fn func(state S, ctx *ctxform.Field[T]) (S, error)) *SelectResolvable[T] {
	field.NoteStateType[T, S](r.FieldNode(), "AfterStateUpdatedAs")
	r.AfterStateUpdatedFn = fieldutil.FieldStateTypeConverter(fn)
	return r
}

// ValidationMessages words this field's validation messages itself. Each key is the catalogue key of the message it
// replaces ("validation.required", "validation.max_length", ...: the keys of translations.En), and each message may
// use the rule's arguments as the catalogue's does (%d, %s, or {0}, {1}), or leave them out. Keys it doesn't list, and
// empty messages, keep the catalogue's wording, and a custom rule's message is its own unless the rule builds it with
// rules.Message. Calling it again replaces the map. With config.TranslateText on, the messages are translated as
// labels are.
//
//	fields.NewInput[Product]("SKU").Required().MaxLength(12).ValidationMessages(map[string]string{
//		"validation.required":   "Every product needs a SKU",
//		"validation.max_length": "A SKU has at most %d characters",
//	})
func (r *SelectResolvable[T]) ValidationMessages(messages map[string]string) *SelectResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.ValidationMessagesMap, messages)
	return r
}

// ValidationMessagesFn is a callback wrapper for ValidationMessages. Its messages are used as they are: translate them
// with i18n.Text if they need it.
func (r *SelectResolvable[T]) ValidationMessagesFn(messages func(ctx *ctxform.Field[T]) (map[string]string, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.BaseFormFieldResolvable.ValidationMessagesMap, messages)
	return r
}

// Inline will make your label sit inline with the field input instead of above it.
func (ir *SelectResolvable[T]) Inline(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&ir.InlineBool, len(on) == 0 || on[0])
	return ir
}

// InlineFn is a callback wrapper for Inline
func (ir *SelectResolvable[T]) InlineFn(value func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&ir.InlineBool, value)
	return ir
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field. See Visible for the inverse.
func (ir *SelectResolvable[T]) Hidden(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) == 0 || on[0])
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *SelectResolvable[T]) HiddenFn(value func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the field visible. By default, all fields are visible. See Hidden for the inverse.
func (ir *SelectResolvable[T]) Visible(on ...bool) *SelectResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, len(on) > 0 && !on[0])
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *SelectResolvable[T]) VisibleFn(value func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, tools.NotFn(value))
	return ir
}

// ExactLength fails if any non-empty value is not exactly length runes.
func (ir *SelectResolvable[T]) ExactLength(length int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func (ir *SelectResolvable[T]) ExactLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int]("ExactLengthFn", fn)))
	return ir
}

// In fails if any non-empty value is not in the allowed set.
func (ir *SelectResolvable[T]) In(allowed ...string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *SelectResolvable[T]) InFn(fn func(ctx *ctxform.Field[T]) (allowed []string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string]("InFn", fn)))
	return ir
}

// Is fails if the submitted values differ from expected — useful for asserting a readonly field was not tampered with.
func (ir *SelectResolvable[T]) Is(expected []string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Is(expected))
	return ir
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func (ir *SelectResolvable[T]) IsFn(fn func(ctx *ctxform.Field[T]) (expected []string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string]("IsFn", fn)))
	return ir
}

// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func (ir *SelectResolvable[T]) LengthBetween(min, max int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func (ir *SelectResolvable[T]) LengthBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max int, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int]("LengthBetweenFn", fn)))
	return ir
}

// MaxLength fails if any non-empty value exceeds length runes.
func (ir *SelectResolvable[T]) MaxLength(length int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLength(length))
	return ir
}

// MaxLengthFn is the dynamic variant of MaxLength; resolves the limit per request.
func (ir *SelectResolvable[T]) MaxLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MaxLengthFn(field.AdaptRuleArgs2[T, int]("MaxLengthFn", fn)))
	return ir
}

// MinLength fails if any non-empty value is shorter than length runes.
func (ir *SelectResolvable[T]) MinLength(length int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLength(length))
	return ir
}

// MinLengthFn is the dynamic variant of MinLength; resolves the minimum per request.
func (ir *SelectResolvable[T]) MinLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.MinLengthFn(field.AdaptRuleArgs2[T, int]("MinLengthFn", fn)))
	return ir
}

// NoImplicitRules disables the validation rules this field adds on its own
// (its type's, such as an email input's, and those of limits such as
// MaxLength), wherever it is called in the chain.
func (ir *SelectResolvable[T]) NoImplicitRules(on ...bool) *SelectResolvable[T] {
	ir.ImplicitRulesBool = len(on) > 0 && !on[0]
	return ir
}

// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *SelectResolvable[T]) NotIn(disallowed ...string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *SelectResolvable[T]) NotInFn(fn func(ctx *ctxform.Field[T]) (disallowed []string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string]("NotInFn", fn)))
	return ir
}

// Prohibited fails if any non-empty value is submitted for this field.
func (r *SelectResolvable[T]) Prohibited() *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *SelectResolvable[T]) ProhibitedFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ProhibitedFn", fn), rules.Prohibited()))
	return r
}

// Prohibits fails if this field has a value and the named other field also has a value.
func (r *SelectResolvable[T]) Prohibits(other string) *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *SelectResolvable[T]) ProhibitsFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string]("ProhibitsFn", fn)))
	return r
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label. Required(false) leaves the
// field optional, dropping the rule an earlier Required added.
func (r *SelectResolvable[T]) Required(on ...bool) *SelectResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.RequiredBool, false)
		r.ValidationRulesArr = rules.WithoutRequired(r.ValidationRulesArr)
		return r
	}
	tools.SetFieldValue(&r.RequiredBool, true)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Required())
	return r
}

// RequiredFn conditionally marks the field required based on the callback's return value.
// Drives both the asterisk indicator and the validation rule per request.
func (r *SelectResolvable[T]) RequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	tools.SetFieldValue(&r.RequiredBool, fn)
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("RequiredFn", fn), rules.Required()))
	return r
}

// Rules adds validation rules to run against this field's value, after the
// rules set so far (Required, Email, earlier Rules calls, ...).
func (r *SelectResolvable[T]) Rules(fns ...*rules.Rule) *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, fns...)
	return r
}

// RulesFn adds rules computed for each request, run alongside the field's other rules (Required, Rules, ...); it replaces none of them. The dynamic counterpart of Rules(...).
func (r *SelectResolvable[T]) RulesFn(fn func(ctx *ctxform.Field[T]) ([]*rules.Rule, error)) *SelectResolvable[T] {
	r.ValidationRulesArr = append(r.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule]("RulesFn", fn)))
	return r
}

// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *SelectResolvable[T]) Same(other string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *SelectResolvable[T]) SameFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string]("SameFn", fn)))
	return ir
}

// Single fails if more than one value is provided.
func (ir *SelectResolvable[T]) Single() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Single())
	return ir
}

// SingleFn runs Single only when the callback returns true.
func (ir *SelectResolvable[T]) SingleFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("SingleFn", fn), rules.Single()))
	return ir
}

// Unique fails when another record has this field's value ("This value is
// already taken"). The form's driver looks for one on every save, and when a
// live update brings a new value. The record being edited and an empty value
// don't count. Text is compared as the driver compares it: SQLite and Postgres
// tell upper and lower case apart, MySQL usually doesn't.
//
// It tells the user, but can't promise: two people may save one value at the
// same time, and a record outside the driver's scope (another tenant's, a
// deleted one) isn't seen. Keep the column's unique index, whose refusal shows
// the general error.
//
// The field must be a column of the form's model holding one text, number or
// bool, and the form needs a driver; otherwise the app doesn't start.
func (r *SelectResolvable[T]) Unique() *SelectResolvable[T] {
	r.FieldNode().SetUnique()
	r.CustomValidationRulesArr = append(r.CustomValidationRulesArr, rules.Unique[T]())
	return r
}

// ValidateFn adds a custom validator to this field. The text of the error it
// returns is shown to the user under the field, as it is, so log an internal
// failure and return rules.NewValidationError with a message written for the
// user.
func (ir *SelectResolvable[T]) ValidateFn(fn rules.CustomValidationCallback[T]) *SelectResolvable[T] {
	ir.CustomValidationRulesArr = append(ir.CustomValidationRulesArr, rules.Custom[T](fn))
	return ir
}

// ArrayContains fails if the value slice does not contain needle at least once.
func (ir *SelectResolvable[T]) ArrayContains(needle string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}

// ArrayContainsFn is the dynamic variant of ArrayContains; resolves the needle per request.
func (ir *SelectResolvable[T]) ArrayContainsFn(fn func(ctx *ctxform.Field[T]) (needle string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayContainsFn(field.AdaptRuleArgs2[T, string]("ArrayContainsFn", fn)))
	return ir
}

// ArrayCount fails if the number of items in the slice is not exactly count.
func (ir *SelectResolvable[T]) ArrayCount(count int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCount(count))
	return ir
}

// ArrayCountFn is the dynamic variant of ArrayCount; resolves the required count per request.
func (ir *SelectResolvable[T]) ArrayCountFn(fn func(ctx *ctxform.Field[T]) (count int, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayCountFn(field.AdaptRuleArgs2[T, int]("ArrayCountFn", fn)))
	return ir
}

// ArrayDistinct fails if any two non-empty items in the slice are equal after trimming.
func (ir *SelectResolvable[T]) ArrayDistinct() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}

// ArrayDistinctFn runs ArrayDistinct only when the callback returns true.
func (ir *SelectResolvable[T]) ArrayDistinctFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ArrayDistinctFn", fn), rules.ArrayDistinct()))
	return ir
}

// ArrayDoesntContain fails if the value slice contains needle anywhere.
func (ir *SelectResolvable[T]) ArrayDoesntContain(needle string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}

// ArrayDoesntContainFn is the dynamic variant of ArrayDoesntContain; resolves the needle per request.
func (ir *SelectResolvable[T]) ArrayDoesntContainFn(fn func(ctx *ctxform.Field[T]) (needle string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayDoesntContainFn(field.AdaptRuleArgs2[T, string]("ArrayDoesntContainFn", fn)))
	return ir
}

// ArrayMaxCount fails if more than max non-empty items are present.
func (ir *SelectResolvable[T]) ArrayMaxCount(max int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}

// ArrayMaxCountFn is the dynamic variant of ArrayMaxCount; resolves the maximum per request.
func (ir *SelectResolvable[T]) ArrayMaxCountFn(fn func(ctx *ctxform.Field[T]) (max int, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMaxCountFn(field.AdaptRuleArgs2[T, int]("ArrayMaxCountFn", fn)))
	return ir
}

// ArrayMinCount fails if fewer than min non-empty items are present.
func (ir *SelectResolvable[T]) ArrayMinCount(min int) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}

// ArrayMinCountFn is the dynamic variant of ArrayMinCount; resolves the minimum per request.
func (ir *SelectResolvable[T]) ArrayMinCountFn(fn func(ctx *ctxform.Field[T]) (min int, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.ArrayMinCountFn(field.AdaptRuleArgs2[T, int]("ArrayMinCountFn", fn)))
	return ir
}

// Alpha fails if any non-empty value contains a character that is not a letter (a-z, A-Z).
func (ir *SelectResolvable[T]) Alpha() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Alpha())
	return ir
}

// AlphaFn runs Alpha only when the callback returns true.
func (ir *SelectResolvable[T]) AlphaFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaFn", fn), rules.Alpha()))
	return ir
}

// AlphaDash fails if any non-empty value contains a character other than letters, digits, hyphens, or underscores.
func (ir *SelectResolvable[T]) AlphaDash() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaDash())
	return ir
}

// AlphaDashFn runs AlphaDash only when the callback returns true.
func (ir *SelectResolvable[T]) AlphaDashFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaDashFn", fn), rules.AlphaDash()))
	return ir
}

// AlphaNumeric fails if any non-empty value contains a character that is not a letter or digit.
func (ir *SelectResolvable[T]) AlphaNumeric() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}

// AlphaNumericFn runs AlphaNumeric only when the callback returns true.
func (ir *SelectResolvable[T]) AlphaNumericFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaNumericFn", fn), rules.AlphaNumeric()))
	return ir
}

// Ascii fails if any byte in any value exceeds the ASCII range (> 127).
func (ir *SelectResolvable[T]) Ascii() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Ascii())
	return ir
}

// AsciiFn runs Ascii only when the callback returns true.
func (ir *SelectResolvable[T]) AsciiFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AsciiFn", fn), rules.Ascii()))
	return ir
}

// DoesntEndWith fails if any non-empty value ends with one of the given suffixes.
func (ir *SelectResolvable[T]) DoesntEndWith(suffixes ...string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}

// DoesntEndWithFn is the dynamic variant of DoesntEndWith; resolves the suffix set per request.
func (ir *SelectResolvable[T]) DoesntEndWithFn(fn func(ctx *ctxform.Field[T]) (suffixes []string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntEndWithFn(field.AdaptRuleArgs2[T, []string]("DoesntEndWithFn", fn)))
	return ir
}

// DoesntStartWith fails if any non-empty value begins with one of the given prefixes.
func (ir *SelectResolvable[T]) DoesntStartWith(prefixes ...string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWith(prefixes...))
	return ir
}

// DoesntStartWithFn is the dynamic variant of DoesntStartWith; resolves the prefix set per request.
func (ir *SelectResolvable[T]) DoesntStartWithFn(fn func(ctx *ctxform.Field[T]) (prefixes []string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.DoesntStartWithFn(field.AdaptRuleArgs2[T, []string]("DoesntStartWithFn", fn)))
	return ir
}

// Email fails if any non-empty value is not a valid RFC 5322 email address.
func (ir *SelectResolvable[T]) Email() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Email())
	return ir
}

// EmailFn runs Email only when the callback returns true.
func (ir *SelectResolvable[T]) EmailFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("EmailFn", fn), rules.Email()))
	return ir
}

// EndsWith fails if any non-empty value does not end with at least one of the given suffixes.
func (ir *SelectResolvable[T]) EndsWith(suffixes ...string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}

// EndsWithFn is the dynamic variant of EndsWith; resolves the suffix set per request.
func (ir *SelectResolvable[T]) EndsWithFn(fn func(ctx *ctxform.Field[T]) (suffixes []string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.EndsWithFn(field.AdaptRuleArgs2[T, []string]("EndsWithFn", fn)))
	return ir
}

// IPAddress fails if any non-empty value is not a valid IPv4 or IPv6 address.
func (ir *SelectResolvable[T]) IPAddress() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddress())
	return ir
}

// IPAddressFn runs IPAddress only when the callback returns true.
func (ir *SelectResolvable[T]) IPAddressFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("IPAddressFn", fn), rules.IPAddress()))
	return ir
}

// IPAddressWithPort fails if any non-empty value is not a valid IP address with a port.
func (ir *SelectResolvable[T]) IPAddressWithPort() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.IPAddressWithPort())
	return ir
}

// IPAddressWithPortFn runs IPAddressWithPort only when the callback returns true.
func (ir *SelectResolvable[T]) IPAddressWithPortFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("IPAddressWithPortFn", fn), rules.IPAddressWithPort()))
	return ir
}

// JSON fails if any non-empty value is not valid JSON.
func (ir *SelectResolvable[T]) JSON() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.JSON())
	return ir
}

// JSONFn runs JSON only when the callback returns true.
func (ir *SelectResolvable[T]) JSONFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("JSONFn", fn), rules.JSON()))
	return ir
}

// Lowercase fails if any value is not entirely lowercase.
func (ir *SelectResolvable[T]) Lowercase() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Lowercase())
	return ir
}

// LowercaseFn runs Lowercase only when the callback returns true.
func (ir *SelectResolvable[T]) LowercaseFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("LowercaseFn", fn), rules.Lowercase()))
	return ir
}

// NotRegex fails if any non-empty value matches the supplied regular expression: the reverse of Regex.
func (ir *SelectResolvable[T]) NotRegex(pattern string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotRegex(pattern))
	return ir
}

// NotRegexFn is the dynamic variant of NotRegex; resolves the pattern per request.
func (ir *SelectResolvable[T]) NotRegexFn(fn func(ctx *ctxform.Field[T]) (pattern string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.NotRegexFn(field.AdaptRuleArgs2[T, string]("NotRegexFn", fn)))
	return ir
}

// Regex fails if any non-empty value does not match the supplied regular expression.
// Use anchors when the entire value must match, such as ^[A-Za-z-]+$.
func (ir *SelectResolvable[T]) Regex(pattern string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Regex(pattern))
	return ir
}

// RegexFn is the dynamic variant of Regex; resolves the pattern per request.
func (ir *SelectResolvable[T]) RegexFn(fn func(ctx *ctxform.Field[T]) (pattern string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.RegexFn(field.AdaptRuleArgs2[T, string]("RegexFn", fn)))
	return ir
}

// StartsWith fails if any non-empty value does not begin with at least one of the given prefixes.
func (ir *SelectResolvable[T]) StartsWith(prefixes ...string) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}

// StartsWithFn is the dynamic variant of StartsWith; resolves the prefix set per request.
func (ir *SelectResolvable[T]) StartsWithFn(fn func(ctx *ctxform.Field[T]) (prefixes []string, run bool, err error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.StartsWithFn(field.AdaptRuleArgs2[T, []string]("StartsWithFn", fn)))
	return ir
}

// Uppercase fails if any value is not entirely uppercase.
func (ir *SelectResolvable[T]) Uppercase() *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Uppercase())
	return ir
}

// UppercaseFn runs Uppercase only when the callback returns true.
func (ir *SelectResolvable[T]) UppercaseFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectResolvable[T] {
	ir.ValidationRulesArr = append(ir.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("UppercaseFn", fn), rules.Uppercase()))
	return ir
}

// END GENERATED METHODS
