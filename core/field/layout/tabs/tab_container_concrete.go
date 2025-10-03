package tabs

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/field"
)

type TabContainerConcrete struct {
	field.BaseFormFieldLayoutConcrete
	TabsArr []*TabConcrete
}

func NewTabContainerConcrete() *TabContainerConcrete {
	return &TabContainerConcrete{
		BaseFormFieldLayoutConcrete: field.BaseFormFieldLayoutConcrete{
			Fields: []field.IFormField{},
		},
	}
}

// Component converts the concrete tab container to it's templ.Component representation
func (tcc *TabContainerConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TabContainer, tcc)
}

func (tcc *TabContainerConcrete) GenerateTabButtons() *blocks.TabButtonsConcrete {
	var tabCollection = collections.NewOrderedMap[string, string]()
	var attributes = make(map[string]templ.Attributes)
	for _, tab := range tcc.TabsArr {
		tabCollection.Set(tab.KeyStr, tab.TitleStr)
		attributes[tab.KeyStr] = map[string]any{
			"@click": "currentTab = " + "'" + tab.KeyStr + "'",
		}
	}

	return blocks.NewTabsConcrete().
		Options(tabCollection).
		OptionAttributes(attributes)
}
