package form

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/core/field"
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
