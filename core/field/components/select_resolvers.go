package components

import (
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/collections"
	iridiumContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	field2 "github.com/iridiumgo/iridium/core/field"
	attributes2 "github.com/iridiumgo/iridium/core/field/attributes"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/types"
	"github.com/iridiumgo/iridium/core/util"
)

func RegisterSelectResolvers[T core.Model]() {
	registerSelectResolvers[T, []string]()
	registerSelectResolvers[T, string]()
}

func registerSelectResolvers[T core.Model, Val types.Value]() {
	// iridium select
	bootstrap.RegisterContextResolver[*SelectResolvable[T, Val], *SelectConcrete, *ctxPage.Field[T]](
		resolvers.SelectResolver,
		func(ctx *ctxPage.Field[T], i *SelectResolvable[T, Val]) (*SelectConcrete, error) {
			var options collections.IOrderedMap[string, string]
			var err error
			// TODO - we may no longer need this search results callback here. Should come from elsewhere...
			if i.SearchResultsCallback != nil {
				options, err = i.SearchResultsCallback(&iridiumContext.SelectSearch{
					Context: ctx.Context,
					Search:  "",
				})
				if err != nil {
					logger.Assert("You had an issue with your search results callback. Reverify")
					return nil, err
				}
			} else {
				options = i.OptionsArr.Get(ctx)
			}

			sc := &SelectConcrete{
				BaseFormFieldConcrete: i.BaseFormFieldResolvable.Resolve(ctx),
				SelectBlock: &field.SelectBlock{
					SearchableBool:     i.SearchableBool.Get(ctx),
					ScrollableBool:     i.ScrollableBool.Get(ctx),
					MultipleBool:       i.MultipleBool.Get(ctx),
					PlaceholderStr:     i.PlaceholderStr.Get(ctx),
					NoResultsTextStr:   i.NoResultsStr.Get(ctx),
					NullableSingleBool: i.NullableSingleBool.Get(ctx),

					OptionsMap:             options,
					GroupedOptionsMap:      i.GroupedOptionsArr.Get(ctx),
					RemoteSearchDebounceMs: i.RemoteSearchDebounceMsInt.Get(ctx),
					RemoteSearchUrlStr:     ctx.GetPanelPath() + i.ActionRouting.SlugStr,
					SearchesRemoteBool:     i.SearchesRemoteBool,
					MaxCountInt:            i.MaxCountInt.Get(ctx),
					MinCountInt:            i.MinCountInt.Get(ctx),
				},
			}
			// Run validation & update concrete form
			sc.FailedValidationBool, sc.ValidationMessageArr = field2.RunFieldValidation(ctx, sc.ValueArr, i.UserDefinedRules.GetRuleList(), sc.GenerateImplicitRules())

			// Generate the alpine keys and labels.
			var liveAttrs templ.Attributes
			sc.AlpineKeysArr, sc.AlpineLabelsArr = getAlpineOptions(sc.ValueArr, options, i, ctx)
			if !sc.DisabledBool && !sc.ReadOnlyBool {
				liveAttrs, err = attributes2.GenerateLiveToggleFieldAttributes(sc.BaseFormFieldConcrete, ctx)
			}
			if err != nil {
				return nil, err
			}
			sc.AttributesMap = util.MergeMaps(liveAttrs, sc.AttributesMap)
			return sc, nil
		},
	)

	// native select
	bootstrap.RegisterContextResolver[*SelectResolvable[T, Val], *SelectNativeConcrete, *ctxPage.Field[T]](
		resolvers.SelectNativeResolver, func(ctx *ctxPage.Field[T], v *SelectResolvable[T, Val]) (*SelectNativeConcrete, error) {
			snc := &SelectNativeConcrete{
				BaseFormFieldConcrete: v.BaseFormFieldResolvable.Resolve(ctx),
				SelectNativeBlock: &field.SelectNativeBlock{
					OptionsArr: v.OptionsArr.Get(ctx),
				},
			}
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
	bootstrap.RegisterActionContextFactoryAllRoutes[*SelectResolvable[T, Val], *ctxPage.Field[T]](
		func(w http.ResponseWriter, r *http.Request, v *SelectResolvable[T, Val]) (*ctxPage.Field[T], error) {
			// TODO - update to take the forms context
			return &ctxPage.Field[T]{
				FormSubmit: ctxPage.FormSubmit[T]{
					Context: iridiumContext.NewContext(r, w),
				},
			}, nil
		},
	)

	// Register Remote Search Resolver. This does not have support for form context right now. We could add that in the future.
	bootstrap.RegisterActionContextFactoryAllRoutes[*SelectResolvable[T, Val], *iridiumContext.SelectSearch](
		func(w http.ResponseWriter, r *http.Request, v *SelectResolvable[T, Val]) (*iridiumContext.SelectSearch, error) {
			search := r.URL.Query().Get("q")
			return &iridiumContext.SelectSearch{
				Context: iridiumContext.NewContext(r, w),
				Search:  search,
			}, nil
		},
	)
	bootstrap.RegisterContextResolver[*SelectResolvable[T, Val], collections.IOrderedMap[string, string], *iridiumContext.SelectSearch](
		resolvers.SelectSearchResolver, func(ctx *iridiumContext.SelectSearch, v *SelectResolvable[T, Val]) (collections.IOrderedMap[string, string], error) {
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
	ctx *ctxPage.Field[T],
) (alpineKeys []string, alpineLabels []string) {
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

	if len(currentKeys) == 0 {
		defaultVal := i.DefaultValueArr.Get(ctx)
		if defaultVal == nil || len(defaultVal) == 0 {
			return nil, nil
		}
		for _, key := range defaultVal {
			alpineKeys = append(alpineKeys, key)
			alpineLabels = append(alpineLabels, findLabel(key))
		}
	} else {
		for _, key := range currentKeys {
			alpineKeys = append(alpineKeys, key)
			alpineLabels = append(alpineLabels, findLabel(key))
		}
	}
	return
}
