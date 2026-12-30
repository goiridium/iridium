package bfield

import (
	stdcontext "context"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/blocks/bfield/constants"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type ISelectBlock interface {
	IFieldBlock
	IsSearchable() bool
	IsScrollable() bool
	IsSingleLine() bool
	IsMultiple() bool
	GetPlaceholder() string
	GetNoResultsText() string
	GetOptions() collections.IOrderedMap[string, string]
	GetDisabledOptionKeys() []string
	IsOptionDisabled(key string) bool
	GetGroupedOptions() collections.IOrderedMap[string, collections.IOrderedMap[string, string]]
	GetAlpineKeys() []string
	GetAlpineLabels() []string
	GetAlpineOptions() (keys []string, labels []string)
	GetRemoteSearchDebounceMs() uint
	GetDefaultLabel() string
	GetRemoteSearchURL() string
	GetMaxCount() int
	IsSearchingRemote() bool
	IsSingleNullable() bool
	GetPrefixIcon() *icon.Icon
	GetPostfixIcon() *icon.Icon
	ShouldMorph() bool
	IsTableFilter() bool
	BlockComponent(block ISelectBlock) templ.Component
}

type SelectBlock struct {
	SearchableBool         bool
	ScrollableBool         bool
	SingleLineBool         bool
	MultipleBool           bool
	PlaceholderStr         string
	NoResultsTextStr       string
	OptionsMap             collections.IOrderedMap[string, string]
	DisabledOptionKeysArr  []string
	GroupedOptionsMap      collections.IOrderedMap[string, collections.IOrderedMap[string, string]]
	AlpineKeysArr          []string
	AlpineLabelsArr        []string
	RemoteSearchDebounceMs uint
	DefaultLabelStr        string
	RemoteSearchURLStr     string
	SearchesRemoteBool     bool
	NullableSingleBool     bool
	MaxCountInt            int
	MinCountInt            int
	PrefixIconObj          *icon.Icon
	PostfixIconObj         *icon.Icon
	MorphBool              bool
	TableFilterBool        bool
}

func NewSelectBlock(contexts ...stdcontext.Context) *SelectBlock {
	ctx := contextFor(contexts)
	return &SelectBlock{
		OptionsMap:        collections.NewOrderedMap[string, string](),
		GroupedOptionsMap: collections.NewOrderedMap[string, collections.IOrderedMap[string, string]](),
		AlpineKeysArr:     []string{},
		AlpineLabelsArr:   []string{},
		PlaceholderStr:    i18n.T(ctx, "fields.select.placeholder"),
		NoResultsTextStr:  i18n.T(ctx, "fields.select.no_options"),
		MaxCountInt:       constants.SelectMaxCount,
		MinCountInt:       constants.SelectMinCount,
		ScrollableBool:    true,
	}
}

func contextFor(contexts []stdcontext.Context) stdcontext.Context {
	if len(contexts) == 0 {
		return nil
	}
	return contexts[0]
}

func (sb *SelectBlock) IsSearchable() bool {
	return sb.SearchableBool
}

func (sb *SelectBlock) IsScrollable() bool {
	return sb.ScrollableBool
}

// IsSingleLine reports whether a multiple select keeps its badges on one row
// that scrolls sideways.
func (sb *SelectBlock) IsSingleLine() bool {
	return sb.SingleLineBool
}

func (sb *SelectBlock) IsMultiple() bool {
	return sb.MultipleBool
}

func (sb *SelectBlock) GetPlaceholder() string {
	return sb.PlaceholderStr
}

func (sb *SelectBlock) GetNoResultsText() string {
	return sb.NoResultsTextStr
}

func (sb *SelectBlock) GetOptions() collections.IOrderedMap[string, string] {
	return sb.OptionsMap
}

func (sb *SelectBlock) GetDisabledOptionKeys() []string {
	return sb.DisabledOptionKeysArr
}

func (sb *SelectBlock) IsOptionDisabled(key string) bool {
	for _, disabledKey := range sb.DisabledOptionKeysArr {
		if key == disabledKey {
			return true
		}
	}
	return false
}

func (sb *SelectBlock) GetGroupedOptions() collections.IOrderedMap[string, collections.IOrderedMap[string, string]] {
	return sb.GroupedOptionsMap
}

func (sb *SelectBlock) GetAlpineKeys() []string {
	return sb.AlpineKeysArr
}

func (sb *SelectBlock) GetAlpineLabels() []string {
	return sb.AlpineLabelsArr
}

func (sb *SelectBlock) GetAlpineOptions() (keys []string, labels []string) {
	return sb.AlpineKeysArr, sb.AlpineLabelsArr
}

func (sb *SelectBlock) GetRemoteSearchDebounceMs() uint {
	return sb.RemoteSearchDebounceMs
}

func (sb *SelectBlock) GetDefaultLabel() string {
	return sb.DefaultLabelStr
}

func (sb *SelectBlock) GetRemoteSearchURL() string {
	return sb.RemoteSearchURLStr
}

func (sb *SelectBlock) GetMaxCount() int {
	return sb.MaxCountInt
}

func (sb *SelectBlock) IsSearchingRemote() bool {
	return sb.RemoteSearchURLStr != "" && sb.SearchableBool && sb.SearchesRemoteBool
}

func (sb *SelectBlock) GetPrefixIcon() *icon.Icon {
	return sb.PrefixIconObj
}

func (sb *SelectBlock) GetPostfixIcon() *icon.Icon {
	return sb.PostfixIconObj
}

func (sb *SelectBlock) IsSingleNullable() bool {
	return sb.MultipleBool == false && sb.NullableSingleBool
}

func (sb *SelectBlock) ShouldMorph() bool {
	return sb.MorphBool
}

func (sb *SelectBlock) IsTableFilter() bool {
	return sb.TableFilterBool
}

func (sb *SelectBlock) BlockComponent(block ISelectBlock) templ.Component {
	return registry.MustResolveTypedView(viewname.SelectBlock, block)
}
