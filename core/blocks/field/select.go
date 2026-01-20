package field

import (
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks/field/constants"
	"github.com/iridiumgo/iridium/core/collections"
)

type ISelectBlock interface {
	IFieldBlock
	IsSearchable() bool
	IsScrollable() bool
	IsMultiple() bool
	GetPlaceholder() string
	GetNoResultsText() string
	GetOptions() collections.IOrderedMap[string, string]
	GetGroupedOptions() collections.IOrderedMap[string, collections.IOrderedMap[string, string]]
	GetAlpineKeys() []string
	GetAlpineLabels() []string
	GetAlpineOptions() (keys []string, labels []string)
	GetAlpineOptionsStr() (keysStr, labelsStr string)
	GetRemoteSearchDebounceMs() uint
	GetDefaultLabel() string
	GetRemoteSearchUrl() string
	IsSearchingRemote() bool
	IsSingleNullable() bool
	BlockComponent(block ISelectBlock) templ.Component
}

type SelectBlock struct {
	SearchableBool         bool
	ScrollableBool         bool
	MultipleBool           bool
	PlaceholderStr         string
	NoResultsTextStr       string
	OptionsMap             collections.IOrderedMap[string, string]
	GroupedOptionsMap      collections.IOrderedMap[string, collections.IOrderedMap[string, string]]
	AlpineKeysArr          []string
	AlpineLabelsArr        []string
	RemoteSearchDebounceMs uint
	DefaultLabelStr        string
	RemoteSearchUrlStr     string
	SearchesRemoteBool     bool
	NullableSingleBool     bool
	MaxCountInt            int
	MinCountInt            int
}

func NewSelectBlock() *SelectBlock {
	return &SelectBlock{
		OptionsMap:        collections.NewOrderedMap[string, string](),
		GroupedOptionsMap: collections.NewOrderedMap[string, collections.IOrderedMap[string, string]](),
		AlpineKeysArr:     []string{},
		AlpineLabelsArr:   []string{},
		PlaceholderStr:    constants.SelectPlaceholder,
		NoResultsTextStr:  constants.SelectNoResults,
		MaxCountInt:       constants.SelectMaxCount,
		MinCountInt:       constants.SelectMinCount,
	}
}

func (sb *SelectBlock) IsSearchable() bool {
	return sb.SearchableBool
}

func (sb *SelectBlock) IsScrollable() bool {
	return sb.ScrollableBool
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

func (sb *SelectBlock) GetRemoteSearchUrl() string {
	return sb.RemoteSearchUrlStr
}

func (sb *SelectBlock) IsSearchingRemote() bool {
	return sb.RemoteSearchUrlStr != "" && sb.SearchableBool && sb.SearchesRemoteBool
}

func (sb *SelectBlock) IsSingleNullable() bool {
	return sb.MultipleBool == false && sb.NullableSingleBool
}

func (sb *SelectBlock) GetAlpineOptionsStr() (keysStr, labelsStr string) {
	keys, labels := sb.GetAlpineOptions()
	if keys == nil || len(keys) == 0 || keys[0] == "" {
		return "[]", "[]"
	}
	return "['" + strings.Join(keys, "','") + "']", "['" + strings.Join(labels, "','") + "']"
}

func (sb *SelectBlock) BlockComponent(block ISelectBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.SelectBlock, block)
}
