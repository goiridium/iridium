package components

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/resolvers"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type ButtonResolvable struct {
	StyleStr util.Resolvable[context.ActionContext, ButtonStyle]
	SizeStr  util.Resolvable[context.ActionContext, ButtonSize]
	IconObj  util.Resolvable[context.ActionContext, *icon.Icon]
}

func NewButtonResolvable(name string) *ButtonResolvable {
	return &ButtonResolvable{}
}

func (br *ButtonResolvable) ResolveToConcrete(ctx *context.ActionContext) *ButtonConcrete {
	return &ButtonConcrete{
		Style: br.StyleStr.Get(ctx),
		Size:  br.SizeStr.Get(ctx),
		Icon:  br.IconObj.Get(ctx),
	}
}

func (br *ButtonResolvable) ResolveToComponent(writer http.ResponseWriter, request *http.Request) templ.Component {
	return bootstrap.ResolveToComponentSafe[ButtonResolvable](
		writer, request, resolvers.ButtonResolver, views.Button, *br,
	)
}
