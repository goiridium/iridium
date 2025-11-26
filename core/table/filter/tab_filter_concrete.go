package filter

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"gorm.io/gorm"
)

type TabFilterConcrete[T core.Model] struct {
	UniversalFilter[T]
	TabsMap         collections.IOrderedMap[string, string]
	AttributesMap   templ.Attributes
	DefaultTabKey   string
	PreSelectTabKey string
}

func NewTabFilterConcrete[T core.Model](name string) *TabFilterConcrete[T] {
	return &TabFilterConcrete[T]{
		UniversalFilter: *NewUniversalFilter[T](name),
		TabsMap:         collections.NewOrderedMap[string, string](),
	}
}

// Local

func (tfc *TabFilterConcrete[T]) TabsRandom(tabs map[string]string) *TabFilterConcrete[T] {
	for k, v := range tabs {
		tfc.TabsMap.Set(k, v)
	}
	return tfc
}

func (tfc *TabFilterConcrete[T]) Tabs(tabs collections.IOrderedMap[string, string]) *TabFilterConcrete[T] {
	tfc.TabsMap = tabs
	return tfc
}

func (tfc *TabFilterConcrete[T]) Attributes(attributes templ.Attributes) *TabFilterConcrete[T] {
	tfc.AttributesMap = attributes
	return tfc
}

func (tfc *TabFilterConcrete[T]) DefaultTab(key string) *TabFilterConcrete[T] {
	tfc.DefaultTabKey = key
	return tfc
}

func (tfc *TabFilterConcrete[T]) PreSelectTab(key string) *TabFilterConcrete[T] {
	tfc.PreSelectTabKey = key
	return tfc
}

// Inherited
func (tfc *TabFilterConcrete[T]) Pinned() *TabFilterConcrete[T] {
	tfc.PinnedBool = true
	return tfc
}

func (tfc *TabFilterConcrete[T]) AboveTable() *TabFilterConcrete[T] {
	tfc.AboveTableBool = true
	return tfc
}

func (tfc *TabFilterConcrete[T]) GormQuery(fn func(query *gorm.DB, ctx context.FilterQueryContext)) *TabFilterConcrete[T] {
	tfc.GormQueryFn = fn
	return tfc
}

// View Interface
func (tfc *TabFilterConcrete[T]) GetName() string {
	return tfc.Key
}

func (tfc *TabFilterConcrete[T]) GetTabsArr() collections.IOrderedMap[string, string] {
	return tfc.TabsMap
}

func (tfc *TabFilterConcrete[T]) GetDefaultTabKey() string {
	if tfc.TabsMap == nil {
		return ""
	}
	if _, present := tfc.TabsMap.Get(tfc.DefaultTabKey); !present || tfc.DefaultTabKey == "" {
		return ""
	}
	return tfc.DefaultTabKey
}

func (tfc *TabFilterConcrete[T]) Component() templ.Component {
	if tfc.TabsMap == nil || tfc.TabsMap.Len() == 0 {
		return templ.NopComponent
	}
	return bootstrap.MustResolveTypedView(views.TableTabsFilter, tfc)
}
