package typed_test

import (
	"testing"

	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/bootstrap/views/typed"
	"github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/table/filter"
	"github.com/goiridium/iridium/internal/registry"
)

// typedViewsModel has no column or filter built for it, so only these calls
// register its views.
type typedViewsModel struct {
	ID uint
}

// ColumnViews and FilterViews register the views of a model's column
// instances and tab filter, which an app can override and wrap. The package
// was removed, so an app that called it no longer compiled.
func TestColumnAndFilterViewsRegisterTheModelsViews(t *testing.T) {
	typed.ColumnViews[typedViewsModel]()
	typed.FilterViews[typedViewsModel]()
	typed.TableViews[typedViewsModel]()
	typed.WidgetViews[typedViewsModel]()

	registered := map[string]bool{}
	_, registered["text"] = registry.ViewFor[*components.TextColumnInstance[typedViewsModel]](views.TextColumn)
	_, registered["icon"] = registry.ViewFor[*components.IconColumnInstance[typedViewsModel]](views.IconColumn)
	_, registered["badge"] = registry.ViewFor[*components.BadgeColumnInstance[typedViewsModel]](views.BadgeColumn)
	_, registered["image"] = registry.ViewFor[*components.ImageColumnInstance[typedViewsModel]](views.ImageColumn)
	_, registered["select"] = registry.ViewFor[*components.SelectColumnInstance[typedViewsModel]](views.SelectColumn)
	_, registered["custom"] = registry.ViewFor[*components.CustomColumnInstance[typedViewsModel]](views.CustomColumn)
	_, registered["tab filter"] = registry.ViewFor[*filter.TabFilterConcrete[typedViewsModel]](views.TableTabsFilter)
	for view, ok := range registered {
		if !ok {
			t.Errorf("the %s view isn't registered for the model", view)
		}
	}
}
