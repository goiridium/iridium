package fields

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	attributes2 "github.com/goiridium/iridium/core/field/attributes"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
	coreRoutes "github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/helpers"
	networkRoutes "github.com/goiridium/iridium/network/routes"
)

func registerSelectResolvers[T core.Model]() {
	registerComponentResolverOnce[*SelectResolvable[T]](func() {
		registerSelectResolver[T]()
	})
}

func registerSelectResolver[T core.Model]() {
	// iridium select
	registry.RegisterContextResolver[*SelectResolvable[T], *SelectConcrete, *ctxform.Field[T]](
		resolvers.SelectResolver,
		func(ctx *ctxform.Field[T], i *SelectResolvable[T]) (*SelectConcrete, error) {
			return resolveSelect(ctx, ctx.Context, i.BaseFormFieldResolvable.Resolve(ctx), i.parts())
		},
	)

	// native select
	registry.RegisterContextResolver[*SelectResolvable[T], *SelectNativeConcrete, *ctxform.Field[T]](
		resolvers.SelectNativeResolver, func(ctx *ctxform.Field[T], v *SelectResolvable[T]) (*SelectNativeConcrete, error) {
			base := v.BaseFormFieldResolvable.Resolve(ctx)
			if onlyChecked(ctx) {
				return &SelectNativeConcrete{BaseFormFieldConcrete: base, SelectNativeBlock: bfield.NewSelectNativeBlock()}, nil
			}
			snc := &SelectNativeConcrete{
				BaseFormFieldConcrete: base,
				SelectNativeBlock: &bfield.SelectNativeBlock{
					OptionsArr:            collections.OrEmpty(v.OptionsArr.Get(ctx)),
					DisabledOptionKeysArr: v.DisabledOptionKeysArr.Get(ctx),
					PlaceholderStr:        v.PlaceholderStr.Get(ctx),
				},
			}
			snc.Validate(ctx, snc.ValueArr, v.UserDefinedRules.GetRules(), snc.GenerateImplicitRules())

			if !snc.DisabledBool && !snc.ReadOnlyBool {
				var err error
				snc.AttributesMap, err = attributes2.GenerateLiveToggleFieldAttributes(snc.BaseFormFieldConcrete, ctx)
				if err != nil {
					return nil, err
				}
			}
			return snc, nil
		},
	)

	// Search Resolver Context Factory
	registry.RegisterActionContextFactoryAllRoutes[*SelectResolvable[T], *ctxform.Field[T]](
		func(w http.ResponseWriter, r *http.Request, v *SelectResolvable[T]) (*ctxform.Field[T], error) {
			// TODO - update to take the forms context
			return &ctxform.Field[T]{
				FormSubmit: ctxform.FormSubmit[T]{
					Context: ctxbase.NewContext(r, w),
				},
			}, nil
		},
	)

	// Register the remote search resolver. Search inputs may arrive in either
	// the query string or the multipart form body used by HTMX.
	registry.RegisterActionContextFactoryAllRoutes[*SelectResolvable[T], *ctxform.SelectSearch](
		func(w http.ResponseWriter, r *http.Request, v *SelectResolvable[T]) (*ctxform.SelectSearch, error) {
			search, err := selectSearchValue(r)
			if err != nil {
				return nil, err
			}
			return &ctxform.SelectSearch{
				Context: ctxbase.NewContext(r, w),
				Search:  search,
			}, nil
		},
	)
	registry.RegisterContextResolver[*SelectResolvable[T], collections.IOrderedMap[string, string], *ctxform.SelectSearch](
		resolvers.SelectSearchResolver, func(ctx *ctxform.SelectSearch, v *SelectResolvable[T]) (collections.IOrderedMap[string, string], error) {
			if v.SearchResultsCallback != nil {
				options, err := v.SearchResultsCallback(ctx)
				if err != nil {
					logger.Error("select %q: search results callback failed: %v", v.Name, err)
					return nil, err
				}
				if options == nil {
					options = collections.NewOrderedMap[string, string]()
				}
				var result collections.IOrderedMap[string, string] = options
				return result, nil
			} else {
				return nil, fmt.Errorf("no search results callback provided")
			}
		},
	)
}

// selectContext is a select's field context, *ctxform.Field[T], as the code
// every model shares uses it.
type selectContext interface {
	fieldContext
	SetArr(path string, value []string) error
}

// selectParts are the parts of a select the code every model shares reads.
type selectParts[C selectContext] struct {
	node      *field.FieldNode
	block     *bfield.SelectBlockResolvable[C]
	rules     []rules.IRule
	routeSlug string
}

func (s *SelectResolvable[T]) parts() selectParts[*ctxform.Field[T]] {
	return selectParts[*ctxform.Field[T]]{
		node:      s.FieldNode(),
		block:     s.SelectBlockResolvable,
		rules:     s.UserDefinedRules.GetRules(),
		routeSlug: s.ActionRouting.SlugStr,
	}
}

func resolveSelect[C selectContext](ctx C, requestContext ctxbase.Context, baseField *field.BaseFormFieldConcrete, s selectParts[C]) (*SelectConcrete, error) {
	if onlyChecked(ctx) {
		if !s.block.SearchesRemoteBool {
			baseField.ValueArr = compactSelectValues(baseField.ValueArr)
		}
		return &SelectConcrete{BaseFormFieldConcrete: baseField, SelectBlock: bfield.NewSelectBlock()}, nil
	}

	var options collections.IOrderedMap[string, string]
	var err error

	// TODO - we may no longer need this search results callback here. Should come from elsewhere...
	if s.block.SearchResultsCallback != nil {
		options, err = s.block.SearchResultsCallback(&ctxform.SelectSearch{
			Context: requestContext,
			Search:  "",
		})
		if err != nil {
			// A failed lookup must not take the whole form down: render
			// the field with its current values (labelled below) only.
			report.Failed(requestContext.Request, fmt.Sprintf("select %q: search results callback", s.node.Name), err)
			options = nil
		}
		if options == nil {
			options = collections.NewOrderedMap[string, string]()
		}
		// A current value outside the first results becomes an option
		// only when it is known: OptionLabelFromValue finds it, or
		// ValidateKey decides instead of the options. Any other key
		// (a forged one, another tenant's record) fails the options
		// rule.
		for _, x := range baseField.ValueArr {
			if x == "" {
				continue
			}
			if _, ok := options.Get(x); ok {
				continue
			}
			label, known := x, s.block.HasCustomKeyValidation
			if s.block.OptionLabelFromValueCallback != nil {
				if found, err := s.block.OptionLabelFromValueCallback(ctx, x); err == nil {
					label, known = found, true
				}
			}
			if known {
				options.Set(x, label)
			}
		}
	} else {
		options = collections.OrEmpty(s.block.OptionsArr.Get(ctx))
	}

	if !s.block.SearchesRemoteBool {
		// A stored value no longer among the options is kept, shown and
		// refused by the options rule until the user changes it, as the
		// native select does; dropping it would save the form without it.
		filtered := compactSelectValues(baseField.ValueArr)
		if !sameSelectValues(baseField.ValueArr, filtered) {
			if ctx.CanMutateState() {
				// "." is this field in the form tree; its data path
				// ("Lines[0].Status" inside a repeater) is not a tree path.
				if err := ctx.SetArr(".", filtered); err != nil {
					return nil, err
				}
			}
			baseField.ValueArr = filtered
		}
	}

	sc := &SelectConcrete{
		BaseFormFieldConcrete: baseField,
		SelectBlock: &bfield.SelectBlock{
			SearchableBool:     s.block.SearchableBool.Get(ctx),
			ScrollableBool:     s.block.ScrollableBool.Get(ctx),
			SingleLineBool:     s.block.SingleLineBool.Get(ctx),
			MultipleBool:       s.block.MultipleBool.Get(ctx),
			PlaceholderStr:     s.block.PlaceholderStr.Get(ctx),
			NoResultsTextStr:   s.block.NoResultsStr.Get(ctx),
			NullableSingleBool: s.block.NullableSingleBool.Get(ctx),

			OptionsMap:             options,
			DisabledOptionKeysArr:  s.block.DisabledOptionKeysArr.Get(ctx),
			GroupedOptionsMap:      collections.OrEmpty(s.block.GroupedOptionsArr.Get(ctx)),
			RemoteSearchDebounceMs: remoteSearchDebounceMs(ctx, s.block),
			RemoteSearchURLStr:     selectRemoteSearchURL(ctx, s),
			SearchesRemoteBool:     s.block.SearchesRemoteBool,
			MaxCountInt:            s.block.MaxCountInt.Get(ctx),
			MinCountInt:            s.block.MinCountInt.Get(ctx),
			PrefixIconObj:          s.block.PrefixIconObj.Get(ctx),
			PostfixIconObj:         s.block.PostfixIconObj.Get(ctx),
		},
		HasCustomKeyValidation: s.block.HasCustomKeyValidation,
	}
	// Add options implicit rule based on select type (fixed content, or searching)

	// Run validation & update concrete form
	sc.Validate(ctx, sc.ValueArr, s.rules, sc.GenerateImplicitRules())

	// Generate the alpine keys and labels.
	var liveAttrs templ.Attributes
	sc.AlpineKeysArr, sc.AlpineLabelsArr = getAlpineOptions(sc.ValueArr, sc.DefaultValueArr, options, s, ctx)
	if !sc.DisabledBool && !sc.ReadOnlyBool {
		liveAttrs, err = attributes2.GenerateLiveToggleFieldAttributes(sc.BaseFormFieldConcrete, ctx)
	}
	if err != nil {
		return nil, err
	}
	sc.AttributesMap = tools.MergeMaps(liveAttrs, sc.AttributesMap)
	return sc, nil
}

func selectSearchValue(r *http.Request) (string, error) {
	// Pasted text often carries spaces around it, which no option has.
	if search := strings.TrimSpace(r.URL.Query().Get("q")); search != "" {
		return search, nil
	}

	if err := helpers.ParseRequestForm(r); err != nil {
		return "", err
	}
	return strings.TrimSpace(r.PostForm.Get("q")), nil
}

func getAlpineOptions[C selectContext](currentKeys, defaultKeys []string,
	options collections.IOrderedMap[string, string],
	s selectParts[C],
	ctx C,
) (alpineKeys []string, alpineLabels []string) {
	seenKeys := make(map[string]struct{})

	// A key that is no longer an option isn't shown. A remote select's
	// options are its first results only, so one without
	// OptionLabelFromValue can't tell, and shows the key.
	findLabel := func(key string) string {
		if label, ok := options.Get(key); ok {
			return label
		}
		if s.block.SearchResultsCallback != nil && s.block.SearchesRemoteBool {
			if s.block.OptionLabelFromValueCallback == nil {
				return key
			}
			if label, err := s.block.OptionLabelFromValueCallback(ctx, key); err == nil {
				return label
			}
		}
		return i18n.T(ctx, "fields.select.unavailable")
	}
	appendOption := func(key string, current bool) {
		if key == "" {
			return
		}
		// A default must be an option; a current value is shown even when it
		// no longer is one, so the user sees what fails validation.
		if !s.block.SearchesRemoteBool && !current {
			if _, ok := options.Get(key); !ok {
				return
			}
		}
		if _, exists := seenKeys[key]; exists {
			return
		}
		seenKeys[key] = struct{}{}
		alpineKeys = append(alpineKeys, key)
		alpineLabels = append(alpineLabels, findLabel(key))
	}

	if len(currentKeys) == 0 {
		for _, key := range defaultKeys {
			appendOption(key, false)
		}
	} else {
		for _, key := range currentKeys {
			appendOption(key, true)
		}
	}
	return
}

// compactSelectValues drops empty values, keeping one when there is nothing
// else (a cleared single select).
func compactSelectValues(values []string) []string {
	filtered := make([]string, 0, len(values))
	hadEmpty := false
	for _, value := range values {
		if value == "" {
			hadEmpty = true
			continue
		}
		filtered = append(filtered, value)
	}
	if len(filtered) == 0 && hadEmpty {
		return []string{""}
	}
	return filtered
}

func sameSelectValues(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// remoteSearchDebounceMs is the select's own remote search debounce, or else
// the InputDebounceMs of the app whose request resolves the select.
func remoteSearchDebounceMs[C selectContext](ctx C, field *bfield.SelectBlockResolvable[C]) uint {
	if field.RemoteSearchDebounceMsInt.IsSet() {
		return field.RemoteSearchDebounceMsInt.Get(ctx)
	}
	return ctxbase.ConfigFor(ctx).GetInputDebounceMs()
}

func selectRemoteSearchURL[C selectContext](ctx C, s selectParts[C]) string {
	fallback := coreRoutes.Join(ctx.PanelPath(), s.routeSlug)
	if s.node.SlugResolver == nil {
		return fallback
	}
	formPath, err := s.node.SlugResolver(ctx)
	if err != nil || strings.TrimSpace(formPath) == "" {
		return fallback
	}
	// The form's search route checks the field, named by its control path,
	// against the form's checkpoint, which the select sends with each search.
	return coreRoutes.Join(ctx.PanelPath(), formPath, networkRoutes.FormSearchRoute) +
		"?field=" + url.QueryEscape(s.node.FormIdentifier())
}
