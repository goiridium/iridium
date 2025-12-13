package components

import (
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/logger"
)

type SelectConcrete struct {
	*field.BaseFormFieldConcrete
	SearchableBool            bool
	ScrollableBool            bool
	MultipleBool              bool
	PlaceholderStr            string
	NoResultsStr              string
	NullableSingleBool        bool
	OptionsArr                collections.IOrderedMap[string, string]
	GroupedOptionsArr         collections.IOrderedMap[string, map[string]string]
	AlpineKeys                []string
	AlpineLabels              []string
	RemoteSearchDebounceMsInt uint

	DefaultLabelStr    string
	RemoteSearchUrl    string
	SearchesRemoteBool bool
}

func NewSelectConcrete(name string) *SelectConcrete {
	return &SelectConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
	}
}

func (i *SelectConcrete) Options(options collections.IOrderedMap[string, string]) *SelectConcrete {
	i.OptionsArr = options
	return i
}

func (i *SelectConcrete) OptionsRandom(options map[string]string) *SelectConcrete {
	i.OptionsArr = collections.NewRandomOrderedMap(options)
	return i
}

func (i *SelectConcrete) SearchesRemote() bool {
	return i.RemoteSearchUrl != "" && i.SearchableBool && i.SearchesRemoteBool
}

func (i *SelectConcrete) SearchesRemoteStr() string {
	return strconv.FormatBool(i.SearchesRemote())
}

func (i *SelectConcrete) IsSearchable() bool {
	return i.SearchableBool
}

func (i *SelectConcrete) IsScrollable() bool {
	return i.ScrollableBool
}

func (i *SelectConcrete) IsMultiple() bool {
	return i.MultipleBool
}

func (i *SelectConcrete) IsMultipleStr() string {
	return strconv.FormatBool(i.MultipleBool)
}

func (i *SelectConcrete) NullableSingleStr() string {
	return strconv.FormatBool(i.NullableSingleBool)
}

func (i *SelectConcrete) GetAlpineOptions() (keys []string, labels []string) {
	return i.AlpineKeys, i.AlpineLabels
}

func (i *SelectConcrete) GetAlpineOptionsStr() (string, string) {
	keys, labels := i.GetAlpineOptions()
	if keys == nil || len(keys) == 0 || keys[0] == "" {
		return "[]", "[]"
	}
	return "['" + strings.Join(keys, "','") + "']", "['" + strings.Join(labels, "','") + "']"
}

func (i *SelectConcrete) Attributes(attr map[string]any) *SelectConcrete {
	i.AttributesMap = attr
	return i
}

func (i *SelectConcrete) DefaultValue(value string) *SelectConcrete {
	i.AlpineKeys = []string{value}
	// try to get label
	if i.OptionsArr == nil {
		logger.Assert("The concrete select variant requires the options method call to precede the default value. You likely have them reversed!")
	}
	label, ok := i.OptionsArr.Get(value)
	if !ok {
		label = value
	}
	i.AlpineLabels = []string{label}
	return i
}

// Other

func (i *SelectConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormSelect, i)
}
