package components

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/field/components/config"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
)

type SelectConcrete struct {
	*field.BaseFormFieldConcrete
	SearchableBool            bool
	ScrollableBool            bool
	MultipleBool              bool
	OptionsArr                collections.IOrderedMap[string, string]
	GroupedOptionsArr         collections.IOrderedMap[string, map[string]string]
	NativeBool                bool
	RemoteSearchDebounceMsInt uint

	DefaultLabelStr string
	Type            config.SelectType
	SearchUrlStr    string
	SearchDelayInt  int
}

func NewSelectConcrete(name string) *SelectConcrete {
	return &SelectConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		SearchDelayInt:        500,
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

func (i *SelectConcrete) GetDebounceRate() string {
	return i.BaseFormFieldConcrete.CDebounce
}

func (i *SelectConcrete) SearchesRemote() bool {
	return i.SearchUrlStr != "" && i.SearchableBool
}

// Other

func (i *SelectConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Select, i)
}
