package components

import (
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/bfield"
	"github.com/iridiumgo/iridium/core/collections"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	attributes2 "github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/core/types"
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
					RemoteSearchURLStr:     ctx.GetPanelPath() + i.ActionRouting.SlugStr,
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

	// Register Remote Search Resolver. This does not have support for form context right now. We could add that in the future.
	bootstrap.RegisterActionContextFactoryAllRoutes[*SelectResolvable[T, Val], *ctxForm.SelectSearch](
		func(w http.ResponseWriter, r *http.Request, v *SelectResolvable[T, Val]) (*ctxForm.SelectSearch, error) {
			search := r.URL.Query().Get("q")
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
