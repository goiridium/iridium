package components

import (
	"fmt"
	"net/http"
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
	attributes2 "github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/logger"
	coreRoutes "github.com/iridiumgo/iridium/core/routes"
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
			var options collections.IOrderedMap[string, string]
			var err error

			baseField := i.BaseFormFieldResolvable.Resolve(ctx)

			// TODO - we may no longer need this search results callback here. Should come from elsewhere...
			if i.SearchResultsCallback != nil {
				options, err = i.SearchResultsCallback(&ctxForm.SelectSearch{
					Context: ctx.Context,
					Search:  "",
				})
				if err != nil {
					logger.Assert("You had an issue with your search results callback. Reverify")
					return nil, err
				}
				for _, x := range baseField.ValueArr {
					if x != "" {
						if _, ok := options.Get(x); !ok {
							label, err := i.OptionLabelFromValueCallback(ctx, x)
							if err != nil {
								label = x
							}
							options.Set(x, label)
						}
					}
				}
			} else {
				options = i.OptionsArr.Get(ctx)
			}

			if !i.SearchesRemoteBool {
				filtered := filterSelectValues(baseField.ValueArr, options)
				if !sameSelectValues(baseField.ValueArr, filtered) {
					if ctx.CanMutateState() {
						if err := ctx.SetArr(i.GetDataPath(), filtered); err != nil {
							return nil, err
						}
					}
					baseField.ValueArr = filtered
				}
			}

			sc := &SelectConcrete{
				BaseFormFieldConcrete: baseField,
				SelectBlock: &bfield.SelectBlock{
					SearchableBool:     i.SearchableBool.Get(ctx),
					ScrollableBool:     i.ScrollableBool.Get(ctx),
					MultipleBool:       i.MultipleBool.Get(ctx),
					PlaceholderStr:     i.PlaceholderStr.Get(ctx),
					NoResultsTextStr:   i.NoResultsStr.Get(ctx),
					NullableSingleBool: i.NullableSingleBool.Get(ctx),

					OptionsMap:             options,
					DisabledOptionKeysArr:  i.DisabledOptionKeysArr.Get(ctx),
					GroupedOptionsMap:      i.GroupedOptionsArr.Get(ctx),
					RemoteSearchDebounceMs: i.RemoteSearchDebounceMsInt.Get(ctx),
<<<<<<< Updated upstream
					RemoteSearchURLStr:     selectRemoteSearchURL(ctx, i),
=======
					RemoteSearchURLStr:     remoteSearchURL(ctx, i),
>>>>>>> Stashed changes
					SearchesRemoteBool:     i.SearchesRemoteBool,
					MaxCountInt:            i.MaxCountInt.Get(ctx),
					MinCountInt:            i.MinCountInt.Get(ctx),
					PrefixIconObj:          i.PrefixIconObj.Get(ctx),
					PostfixIconObj:         i.PostfixIconObj.Get(ctx),
				},
				HasCustomKeyValidation: i.HasCustomKeyValidation,
			}
			// Add options implicit rule based on select type (fixed content, or searching)

			// Run validation & update concrete form
			sc.Validate(ctx, sc.ValueArr, i.UserDefinedRules.GetRules(), sc.GenerateImplicitRules())

			// Generate the alpine keys and labels.
			var liveAttrs templ.Attributes
			sc.AlpineKeysArr, sc.AlpineLabelsArr = getAlpineOptions(sc.ValueArr, options, i, ctx)
			if !sc.DisabledBool && !sc.ReadOnlyBool {
				liveAttrs, err = attributes2.GenerateLiveToggleFieldAttributes(sc.BaseFormFieldConcrete, ctx)
			}
			if err != nil {
				return nil, err
			}
			sc.AttributesMap = tools.MergeMaps(liveAttrs, sc.AttributesMap)
			return sc, nil
		},
	)

	// native select
	bootstrap.RegisterContextResolver[*SelectResolvable[T, Val], *SelectNativeConcrete, *ctxForm.Field[T]](
		resolvers.SelectNativeResolver, func(ctx *ctxForm.Field[T], v *SelectResolvable[T, Val]) (*SelectNativeConcrete, error) {
			snc := &SelectNativeConcrete{
				BaseFormFieldConcrete: v.BaseFormFieldResolvable.Resolve(ctx),
				SelectNativeBlock: &bfield.SelectNativeBlock{
					OptionsArr:            v.OptionsArr.Get(ctx),
					DisabledOptionKeysArr: v.DisabledOptionKeysArr.Get(ctx),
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
<<<<<<< Updated upstream
			search, err := selectSearchValue(r)
			if err != nil {
				return nil, err
			}
=======
			search := remoteSearchQuery(r)
>>>>>>> Stashed changes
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
					logger.Assert("You had an issue with your search results callback. Reverify")
					return nil, err
				}
				var result collections.IOrderedMap[string, string] = options
				return result, nil
			} else {
				return nil, fmt.Errorf("no search results callback provided")
			}
		},
	)
}

<<<<<<< Updated upstream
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
=======
// remoteSearchURL derives the same panel-relative route used when the field's
// nested action is registered. The field resolver is copied per form render,
// so reading ActionRouting.SlugStr here can leave the browser with its default
// field slug instead of the composed page/action route.
func remoteSearchURL[T core.Model, Val types.Value](ctx *ctxForm.Field[T], field *SelectResolvable[T, Val]) string {
	if field.SlugResolver == nil {
		return ctx.GetPanelPath() + field.ActionRouting.SlugStr
	}

	formRoute, err := field.SlugResolver(ctx)
	if err != nil {
		return ctx.GetPanelPath() + field.ActionRouting.SlugStr
	}
	return ctx.GetPanelPath() + formRoute + networkRoutes.FormActions + "search/" + field.Name
}

func remoteSearchQuery(r *http.Request) string {
	if r == nil {
		return ""
	}
	if search := r.URL.Query().Get("q"); search != "" {
		return search
	}
	if err := r.ParseForm(); err != nil {
		return ""
	}
	return r.Form.Get("q")
>>>>>>> Stashed changes
}

func getAlpineOptions[T core.Model, Val types.Value](currentKeys []string,
	options collections.IOrderedMap[string, string],
	i *SelectResolvable[T, Val],
	ctx *ctxForm.Field[T],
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
			if i.SearchResultsCallback != nil && i.SearchesRemoteBool {
				// if we don't have a matching key in our first batch of options, we need to use the callback to get the label
				label, err = i.OptionLabelFromValueCallback(ctx, key)
				if err != nil {
					label = key
				}
			} else {
				label = key
			}
		}
		return label
	}
	appendOption := func(key string) {
		if key == "" {
			return
		}
		if !i.SearchesRemoteBool {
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
		defaultVal := i.DefaultValueArr.Get(ctx)
		if defaultVal == nil || len(defaultVal) == 0 {
			return nil, nil
		}
		for _, key := range defaultVal {
			appendOption(key)
		}
	} else {
		for _, key := range currentKeys {
			appendOption(key)
		}
	}
	return
}

func filterSelectValues(values []string, options collections.IOrderedMap[string, string]) []string {
	filtered := make([]string, 0, len(values))
	hadEmpty := false
	for _, value := range values {
		if value == "" {
			hadEmpty = true
			continue
		}
		if _, ok := options.Get(value); ok {
			filtered = append(filtered, value)
		}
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

func selectRemoteSearchURL[T core.Model, Val types.Value](ctx *ctxForm.Field[T], field *SelectResolvable[T, Val]) string {
	fallback := coreRoutes.Join(ctx.GetPanelPath(), field.ActionRouting.SlugStr)
	if field.SlugResolver == nil {
		return fallback
	}
	formPath, err := field.SlugResolver(ctx)
	if err != nil || strings.TrimSpace(formPath) == "" {
		return fallback
	}
	return coreRoutes.Join(ctx.GetPanelPath(), formPath, networkRoutes.FormActions, "search/"+field.Name)
}
