package form

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/core/util"
)

type FormInstance[T any] struct {
	ConcreteForm  *ConcreteForm[T]
	Fields        []field.Field
	SubmitRoute   string
	SubmitVisible bool
}

func (fi *FormInstance[T]) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[FormInstance[T]](bootstrap.FormViewBase, fi))
}
