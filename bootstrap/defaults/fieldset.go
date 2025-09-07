package defaults

import (
	"net/http"

	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/context"
	fieldsetCore "github.com/asosick/iridium/core/fieldset"
	fieldsetView "github.com/asosick/iridium/view/fieldset"
)

func fieldset() {

	bootstrap.RegisterNamedView[fieldsetCore.TextConcrete](
		views.TextFieldSet,
		func(u fieldsetCore.TextConcrete) (templ.Component, error) {
			return fieldsetView.NewText(u).Component(), nil
		},
	)

	bootstrap.RegisterNamedResolver[fieldsetCore.TextResolvable[*context.ActionContext]](
		resolvers.TextResolver,
		func(w http.ResponseWriter, r *http.Request, v fieldsetCore.TextResolvable[*context.ActionContext]) (bootstrap.Resolvable, error) {
			return bootstrap.ResolvableFunc(
				func(w http.ResponseWriter, r *http.Request) (any, error) {
					ctx := context.NewActionContext(r, w)
					return v.ResolveToConcrete(ctx), nil
				},
			), nil
		},
	)
}
