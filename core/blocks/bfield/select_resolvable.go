package bfield

import (
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/blocks/bfield/constants"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
)

type SelectBlockResolvable[Ctx ctxbase.CustomContext] struct {
	SearchableBool               tools.Resolvable[Ctx, bool]
	ScrollableBool               tools.Resolvable[Ctx, bool]
	SingleLineBool               tools.Resolvable[Ctx, bool]
	MultipleBool                 tools.Resolvable[Ctx, bool]
	OptionsArr                   tools.Resolvable[Ctx, collections.IOrderedMap[string, string]]
	DisabledOptionKeysArr        tools.Resolvable[Ctx, []string]
	GroupedOptionsArr            tools.Resolvable[Ctx, collections.IOrderedMap[string, collections.IOrderedMap[string, string]]]
	NativeBool                   bool
	RemoteSearchDebounceMsInt    tools.Resolvable[Ctx, uint]
	PlaceholderStr               tools.Resolvable[Ctx, string]
	NoResultsStr                 tools.Resolvable[Ctx, string]
	NullableSingleBool           tools.Resolvable[Ctx, bool]
	SearchResultsCallback        func(ctx *ctxform.SelectSearch) (collections.IOrderedMap[string, string], error)
	GroupedSearchResultsCallback func(ctx *ctxform.SelectSearch) (collections.IOrderedMap[string, map[string]string], error)
	// OptionLabelFromValueCallback looks up the label of a key outside the
	// loaded options. Nil means no lookup; an error means the key is unknown.
	OptionLabelFromValueCallback func(ctx Ctx, value string) (string, error)
	SearchesRemoteBool           bool
	MaxCountInt                  tools.Resolvable[Ctx, int]
	MinCountInt                  tools.Resolvable[Ctx, int]
	// HasCustomKeyValidation is set by ValidateKey: the developer's rule, not
	// the loaded options, decides which keys a remote-search select accepts.
	HasCustomKeyValidation bool
	PrefixIconObj          tools.Resolvable[Ctx, *icon.Icon]
	PostfixIconObj         tools.Resolvable[Ctx, *icon.Icon]
}

func NewSelectBlockResolvable[Ctx ctxbase.CustomContext]() *SelectBlockResolvable[Ctx] {
	return &SelectBlockResolvable[Ctx]{

		ScrollableBool:        tools.Resolvable[Ctx, bool]{StaticValue: true, IsStatic: true},
		OptionsArr:            tools.Resolvable[Ctx, collections.IOrderedMap[string, string]]{StaticValue: collections.NewOrderedMap[string, string](), IsStatic: true},
		DisabledOptionKeysArr: tools.Resolvable[Ctx, []string]{StaticValue: []string{}, IsStatic: true},
		GroupedOptionsArr:     tools.Resolvable[Ctx, collections.IOrderedMap[string, collections.IOrderedMap[string, string]]]{StaticValue: collections.NewOrderedMap[string, collections.IOrderedMap[string, string]](), IsStatic: true},
		PlaceholderStr: tools.Resolvable[Ctx, string]{
			Resolver: func(ctx Ctx) (string, error) { return i18n.T(ctx, "fields.select.placeholder"), nil },
		},
		NoResultsStr: tools.Resolvable[Ctx, string]{
			Resolver: func(ctx Ctx) (string, error) { return i18n.T(ctx, "fields.select.no_options"), nil },
		},
		MaxCountInt: tools.Resolvable[Ctx, int]{StaticValue: constants.SelectMaxCount, IsStatic: true},
		MinCountInt: tools.Resolvable[Ctx, int]{StaticValue: constants.SelectMinCount, IsStatic: true},
	}
}

func (i *SelectBlockResolvable[Ctx]) Clone() *SelectBlockResolvable[Ctx] {
	return &SelectBlockResolvable[Ctx]{
		SearchableBool:               i.SearchableBool,
		ScrollableBool:               i.ScrollableBool,
		SingleLineBool:               i.SingleLineBool,
		MultipleBool:                 i.MultipleBool,
		NullableSingleBool:           i.NullableSingleBool,
		PlaceholderStr:               i.PlaceholderStr,
		NoResultsStr:                 i.NoResultsStr,
		OptionsArr:                   i.OptionsArr,
		DisabledOptionKeysArr:        i.DisabledOptionKeysArr,
		GroupedOptionsArr:            i.GroupedOptionsArr,
		NativeBool:                   i.NativeBool,
		RemoteSearchDebounceMsInt:    i.RemoteSearchDebounceMsInt,
		SearchResultsCallback:        i.SearchResultsCallback,
		GroupedSearchResultsCallback: i.GroupedSearchResultsCallback,
		OptionLabelFromValueCallback: i.OptionLabelFromValueCallback,
		SearchesRemoteBool:           i.SearchesRemoteBool,
		MaxCountInt:                  i.MaxCountInt,
		MinCountInt:                  i.MinCountInt,
		PrefixIconObj:                i.PrefixIconObj,
		PostfixIconObj:               i.PostfixIconObj,
		HasCustomKeyValidation:       i.HasCustomKeyValidation,
	}
}
