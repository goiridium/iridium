package components

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/collections"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/core/field"
	attributes2 "github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/logger"
	coreRoutes "github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/core/types"
	networkRoutes "github.com/iridiumgo/iridium/network/routes"
)

func registerSelectResolvers[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*SelectResolvable[T, Val]](func() {
		registerSelectResolver[T, Val]()
	})
}

func registerSelectResolver[T core.Model, Val types.Value]() {
	// iridium select
	bootstrap.RegisterContextResolver[*SelectResolvable[T, Val], *SelectConcrete, *ctxForm.Field[T]](
		resolvers.SelectResolver,
		func(ctx *ctxForm.Field[T], i *SelectResolvable[T, Val]) (*SelectConcrete, error) {
			return resolveSelect(ctx, ctx.Context, i.BaseFormFieldResolvable.Resolve(ctx), i.parts())
		},
	)

	// native select
	bootstrap.RegisterContextResolver[*SelectResolvable[T, Val], *SelectNativeConcrete, *ctxForm.Field[T]](
		resolvers.SelectNativeResolver, func(ctx *ctxForm.Field[T], v *SelectResolvable[T, Val]) (*SelectNativeConcrete, error) {
			snc := &SelectNativeConcrete{
				BaseFormFieldConcrete: v.BaseFormFieldResolvable.Resolve(ctx),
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
	bootstrap.RegisterActionContextFactoryAllRoutes[*SelectResolvable[T, Val], *ctxForm.Field[T]](
		func(w http.ResponseWriter, r *http.Request, v *SelectResolvable[T, Val]) (*ctxForm.Field[T], error) {
			// TODO - update to take the forms context
			return &ctxForm.Field[T]{
				FormSubmit: ctxForm.FormSubmit[T]{
					Context: iridiumContext.NewContext(r, w),
				},
			}, nil
		},
	)

	// Register the remote search resolver. Search inputs may arrive in either
	// the query string or the multipart form body used by HTMX.
	bootstrap.RegisterActionContextFactoryAllRoutes[*SelectResolvable[T, Val], *ctxForm.SelectSearch](
		func(w http.ResponseWriter, r *http.Request, v *SelectResolvable[T, Val]) (*ctxForm.SelectSearch, error) {
			search, err := selectSearchValue(r)
			if err != nil {
				return nil, err
			}
			return &ctxForm.SelectSearch{
				Context: iridiumContext.NewContext(r, w),
				Search:  search,
			}, nil
		},
	)
	bootstrap.RegisterContextResolver[*SelectResolvable[T, Val], collections.IOrderedMap[string, string], *ctxForm.SelectSearch](
		resolvers.SelectSearchResolver, func(ctx *ctxForm.SelectSearch, v *SelectResolvable[T, Val]) (collections.IOrderedMap[string, string], error) {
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

// selectContext is a select's field context, *ctxForm.Field[T], as the code
// every model shares uses it.
type selectContext interface {
	ctxRules.ICtxRule
	iridiumContext.CustomContext
	CanMutateState() bool
	SetArr(path string, value []string) error
}

// selectParts are the parts of a select the code every model shares reads.
type selectParts[C selectContext] struct {
	node      *field.FieldNode
	block     *bfield.SelectBlockResolvable[C]
	defaults  tools.Resolvable[C, []string]
	rules     []rules.IRule
	routeSlug string
}

func (s *SelectResolvable[T, Val]) parts() selectParts[*ctxForm.Field[T]] {
	return selectParts[*ctxForm.Field[T]]{
		node:      s.FieldNode(),
		block:     s.SelectBlockResolvable,
		defaults:  s.DefaultValueArr,
		rules:     s.UserDefinedRules.GetRules(),
		routeSlug: s.ActionRouting.SlugStr,
	}
}

func resolveSelect[C selectContext](ctx C, requestContext iridiumContext.Context, baseField *field.BaseFormFieldConcrete, s selectParts[C]) (*SelectConcrete, error) {
	var options collections.IOrderedMap[string, string]
	var err error

	// TODO - we may no longer need this search results callback here. Should come from elsewhere...
	if s.block.SearchResultsCallback != nil {
		options, err = s.block.SearchResultsCallback(&ctxForm.SelectSearch{
			Context: requestContext,
			Search:  "",
		})
		if err != nil {
			// A failed lookup must not take the whole form down: render
			// the field with its current values (labelled below) only.
			logger.Error("select %q: search results callback failed: %v", s.node.Name, err)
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
	sc.AlpineKeysArr, sc.AlpineLabelsArr = getAlpineOptions(sc.ValueArr, options, s, ctx)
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
	if search := r.URL.Query().Get("q"); search != "" {
		return search, nil
	}

	if strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
		maxMemory := int64(32 << 20)
		if config.Config != nil && config.Config.MultiPartFormSizeBytes > 0 {
			maxMemory = config.Config.MultiPartFormSizeBytes
		}
		if err := r.ParseMultipartForm(maxMemory); err != nil {
			return "", err
		}
		if r.MultipartForm == nil {
			return "", nil
		}
		values := r.MultipartForm.Value["q"]
		if len(values) == 0 {
			return "", nil
		}
		return values[0], nil
	}

	if err := r.ParseForm(); err != nil {
		return "", err
	}
	return r.PostForm.Get("q"), nil
}

func getAlpineOptions[C selectContext](currentKeys []string,
	options collections.IOrderedMap[string, string],
	s selectParts[C],
	ctx C,
) (alpineKeys []string, alpineLabels []string) {
	seenKeys := make(map[string]struct{})

	// Find the default label by key. We check the provided options first to see if a key matches, if not and there
	// is a callback for fetching the label, well use that. If error, or no callback and no default matching
	// we set the label to the key value.
	findLabel := func(key string) string {
		// if searching remote we need to re-query for the user.
		// first check if options has our label already
		var err error
		label, ok := options.Get(key)
		if !ok {
			if s.block.SearchResultsCallback != nil && s.block.SearchesRemoteBool && s.block.OptionLabelFromValueCallback != nil {
				// if we don't have a matching key in our first batch of options, we need to use the callback to get the label
				label, err = s.block.OptionLabelFromValueCallback(ctx, key)
				if err != nil {
					label = key
				}
			} else {
				label = key
			}
		}
		return label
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
		defaultVal := s.defaults.Get(ctx)
		if defaultVal == nil || len(defaultVal) == 0 {
			return nil, nil
		}
		for _, key := range defaultVal {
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
// the app's InputDebounceMs as configured when the select resolves.
func remoteSearchDebounceMs[C selectContext](ctx C, field *bfield.SelectBlockResolvable[C]) uint {
	if field.RemoteSearchDebounceMsInt.IsSet() {
		return field.RemoteSearchDebounceMsInt.Get(ctx)
	}
	return config.Config.GetInputDebounceMs()
}

func selectRemoteSearchURL[C selectContext](ctx C, s selectParts[C]) string {
	fallback := coreRoutes.Join(ctx.GetPanelPath(), s.routeSlug)
	if s.node.SlugResolver == nil {
		return fallback
	}
	formPath, err := s.node.SlugResolver(ctx)
	if err != nil || strings.TrimSpace(formPath) == "" {
		return fallback
	}
	// The form's search route checks the field, named by its control path,
	// against the form's checkpoint, which the select sends with each search.
	return coreRoutes.Join(ctx.GetPanelPath(), formPath, networkRoutes.FormSearchRoute) +
		"?field=" + url.QueryEscape(s.node.FormIdentifier())
}
