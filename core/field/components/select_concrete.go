package components

import (
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	field2 "github.com/iridiumgo/iridium/core/blocks/field"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/logger"
)

type SelectConcrete struct {
	*field.BaseFormFieldConcrete
	*field2.SelectBlock
}

func NewSelectConcrete(name string) *SelectConcrete {
	return &SelectConcrete{
		BaseFormFieldConcrete: field.NewBaseFormFieldConcrete(name),
		SelectBlock:           field2.NewSelectBlock(),
	}
}

func (i *SelectConcrete) GetName() string {
	return i.FormPathNameStr
}

// Setters

func (i *SelectConcrete) Options(options collections.IOrderedMap[string, string]) *SelectConcrete {
	i.OptionsMap = options
	return i
}

func (i *SelectConcrete) OptionsRandom(options map[string]string) *SelectConcrete {
	i.OptionsMap = collections.NewRandomOrderedMap(options)
	return i
}

// Getters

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
	i.AlpineKeysArr = []string{value}
	// try to get label
	if i.OptionsMap == nil {
		logger.Assert("The concrete select variant requires the options method call to precede the default value. You likely have them reversed!")
	}
	label, ok := i.OptionsMap.Get(value)
	if !ok {
		label = value
	}
	i.AlpineLabelsArr = []string{label}
	return i
}

// Other

func (i *SelectConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormSelect, i)
}
