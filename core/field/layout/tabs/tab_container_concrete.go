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
	DefaultTabStr string
	AsideBool     bool
}

func NewTabContainerConcrete() *TabContainerConcrete {
	return &TabContainerConcrete{
		BaseFormFieldLayoutConcrete: &field.BaseFormFieldLayoutConcrete{
			Fields: []field.IField{},
		},
	}
}

func (tcc *TabContainerConcrete) Component() templ.Component {
	if tcc.HiddenBool {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.TabContainer, tcc)
}

func (tcc *TabContainerConcrete) GetDefaultTabKey() string {
	findByKey := func(key string) (*TabConcrete, bool) {
		for _, tab := range tcc.Fields {
			tc, ok := tab.(*TabConcrete)
			if ok && tc.GetID() == key {
				return tc, true
			}
		}
		return nil, false
	}

	findNotDisabled := func() (*TabConcrete, bool) {
		for _, tab := range tcc.Fields {
			tc, ok := tab.(*TabConcrete)
			if ok && tc.IsDisabled() == false {
				return tc, true
			}
		}
		return nil, false
	}

	if tcc.DefaultTabStr != "" {
		tab, found := findByKey(tcc.DefaultTabStr)
		if !found {
			logger.Assert("Your default tab key of %s does not belong to a tab.", tcc.DefaultTabStr)
		}
		if !tab.IsDisabled() {
			return tab.IDStr
		}
		fallback, found := findNotDisabled()
		if !found {
			return ""
		}
		return fallback.IDStr
	}
	if len(tcc.Fields) > 0 {
		tab, found := findNotDisabled()
		if !found {
			return ""
		}
		return tab.IDStr
	}
	return ""
}
