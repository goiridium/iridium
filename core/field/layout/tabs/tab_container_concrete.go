package tabs

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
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
	return registry.MustResolveTypedView(viewname.TabContainer, tcc)
}

// VisibleTabs returns the tabs to render, in order. A tab hidden with
// Hidden/HiddenFn/VisibleFn gets neither a tab button nor a panel. A tab
// without SchemaColumns of its own takes the container's.
func (tcc *TabContainerConcrete) VisibleTabs() []*TabConcrete {
	visible := make([]*TabConcrete, 0, len(tcc.Fields))
	for _, f := range tcc.Fields {
		if tab, ok := f.(*TabConcrete); ok && !tab.IsHidden() {
			// The container's SchemaColumns lay out every tab that sets none.
			if len(tab.GridColumnMap) == 0 && len(tcc.GridColumnMap) > 0 {
				tab.GridColumnMap = tcc.GridColumnMap
			}
			visible = append(visible, tab)
		}
	}
	return visible
}

// TabUnvisitable reports whether a tab can't be opened: it is disabled while
// the container isn't. A disabled container (or form, as on a record's view
// page) disables every tab, and all of them can still be read.
func (tcc *TabContainerConcrete) TabUnvisitable(tab *TabConcrete) bool {
	return tab.IsDisabled() && !tcc.IsDisabled()
}

// GetDefaultTabKey returns the tab to open first: the configured default when
// it is visible and can be opened, otherwise the first visible tab that can,
// or "" when there is none.
func (tcc *TabContainerConcrete) GetDefaultTabKey() string {
	visible := tcc.VisibleTabs()
	firstEnabled := func() string {
		for _, tab := range visible {
			if !tcc.TabUnvisitable(tab) {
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
			if tcc.TabUnvisitable(tab) {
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
