package form

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type FormConcrete struct {
	FieldsArr         []field.IField
	SubmitRouteStr    string
	SubmitVisibleBool bool
}

func (fi *FormConcrete) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[FormConcrete](views.FormViewBase, fi))
}
