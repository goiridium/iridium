package tabs

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
)

type TabContainerConcrete struct {
	field.BaseFormFieldLayoutConcrete
	TabsArr       []*TabConcrete
	DefaultTabStr string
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

func (tcc *TabContainerConcrete) GetDefaultTabKey() string {
	if tcc.DefaultTabStr != "" {
		return tcc.DefaultTabStr
	}
	if len(tcc.TabsArr) > 0 {
		return tcc.TabsArr[0].KeyStr
	}
	return ""
}
