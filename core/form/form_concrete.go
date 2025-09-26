package form

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/field"
)

type FormConcrete struct {
	FieldsArr         []field.IField
	FooterActions     []action.IResolvableAction
	GridColumnsMap    map[string]int
	SubmitRouteStr    string
	SubmitVisibleBool bool
}

func (fi *FormConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.FormViewBase, fi)
}
