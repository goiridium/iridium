package tabs

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/internal/registry"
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
	return registry.MustResolveTypedView(views.TabContainer, tcc)
}

// VisibleTabs returns the tabs to render, in order. A tab hidden with
// Hidden/HiddenFn/VisibleFn gets neither a tab button nor a panel.
func (tcc *TabContainerConcrete) VisibleTabs() []*TabConcrete {
	visible := make([]*TabConcrete, 0, len(tcc.Fields))
	for _, f := range tcc.Fields {
		if tab, ok := f.(*TabConcrete); ok && !tab.IsHidden() {
			visible = append(visible, tab)
		}
	}
	return visible
}

// GetDefaultTabKey returns the tab to open first: the configured default when
// it is visible and enabled, otherwise the first visible enabled tab, or ""
// when there is none.
func (tcc *TabContainerConcrete) GetDefaultTabKey() string {
	visible := tcc.VisibleTabs()
	firstEnabled := func() string {
		for _, tab := range visible {
			if !tab.IsDisabled() {
				return tab.IDStr
			}
		}
		return ""
	}

	if tcc.DefaultTabStr == "" {
		return firstEnabled()
	}
	key := defaultTabKey(tcc.DefaultTabStr)
	for _, tab := range visible {
		if tab.GetID() == key {
			if tab.IsDisabled() {
				return firstEnabled()
			}
			return tab.IDStr
		}
	}
	// A default hidden for this request is expected (HiddenFn); a key that
	// matches no tab at all is a configuration or DefaultTabFn mistake. Either
	// way the form still renders with the first usable tab open.
	if !tcc.hasTab(key) {
		logger.Warn("tab container %q: default tab %q does not match any tab", tcc.GetName(), tcc.DefaultTabStr)
	}
	return firstEnabled()
}

// defaultTabKey is the id of the tab DefaultTab names: a tab's id is its name
// with spaces and dots turned into underscores, so "My Tab" and its id
// "My_Tab" both name it.
func defaultTabKey(name string) string {
	return fieldutil.SanitizeNameToID(name)
}

func (tcc *TabContainerConcrete) hasTab(key string) bool {
	for _, f := range tcc.Fields {
		if tab, ok := f.(*TabConcrete); ok && tab.GetID() == key {
			return true
		}
	}
	return false
}
