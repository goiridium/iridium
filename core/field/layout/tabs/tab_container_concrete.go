package tabs

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/logger"
)

type TabContainerConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	TabsArr       []*TabConcrete
	DefaultTabStr string
	AsideBool     bool
}

func NewTabContainerConcrete() *TabContainerConcrete {
	return &TabContainerConcrete{
		BaseFormFieldLayoutConcrete: &field.BaseFormFieldLayoutConcrete{
			Fields: []field.IFormField{},
		},
	}
}

// Component converts the concrete tab container to it's templ.Component representation
func (tcc *TabContainerConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TabContainer, tcc)
}

func (tcc *TabContainerConcrete) GetDefaultTabKey() string {
	findByKey := func(key string) (*TabConcrete, bool) {
		for _, tab := range tcc.TabsArr {
			if tab.KeyStr == key {
				return tab, true
			}
		}
		return nil, false
	}

	findNotDisabled := func(key string) (*TabConcrete, bool) {
		for _, tab := range tcc.TabsArr {
			if tab.DisabledBool == false {
				return tab, true
			}
		}
		return nil, false
	}

	if tcc.DefaultTabStr != "" {
		tab, found := findByKey(tcc.DefaultTabStr)
		if !found {
			logger.Assert("Your default tab key of %s does not belong to a tab.", tcc.DefaultTabStr)
		}
		tab, found = findNotDisabled(tcc.DefaultTabStr)
		if !found {
			return ""
		}
		return tab.KeyStr
	}
	if len(tcc.TabsArr) > 0 {
		tab, found := findNotDisabled(tcc.DefaultTabStr)
		if !found {
			return ""
		}
		return tab.KeyStr
	}
	return ""
}
