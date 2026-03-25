package form

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/iridium/id"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/field"
)

type FormConcrete struct {
	*id.FEIdable
	FieldsArr         []field.IField
	FooterActions     []actions.IActionConcrete
	GridColumnsMap    map[string]int
	ActionRouteStr    string
	LiveRouteStr      string
	DataRouteStr      string
	SubmitVisibleBool bool
	DisabledBool      bool
	TouchedFields     []string
	HideFooterBool    bool
}

func (fi *FormConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormViewBase, fi)
}
