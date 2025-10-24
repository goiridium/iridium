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
	field.BaseFormFieldConcrete
	OptionsArr      collections.IOrderedMap[string, string]
	DefaultLabelStr string
	Type            config.SelectType
}

func NewSelectConcrete(name string) *SelectConcrete {
	return &SelectConcrete{
		BaseFormFieldConcrete: field.BaseFormFieldConcrete{
			BaseFieldConcrete: field.BaseFieldConcrete{
				NameStr: name,
			},
		},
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

// Other

func (i *SelectConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.Select, i)
}
