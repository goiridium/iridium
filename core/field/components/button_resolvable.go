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

// All resolvable fields need to allow the context to be passe in
// You then will register a specific resolver for that context and for the type if applicable
// Contexts should have methods to auto generate themselves based off the request. (may not be possible)
// Regardless, this hard setting of the context is silly.
// Either set it hard, or make it dynamic.

type ButtonResolvable struct {
	LabelStr util.Resolvable[context.ActionContext, string]
	IconObj  util.Resolvable[context.ActionContext, *icon.Icon]
	StyleStr util.Resolvable[context.ActionContext, ButtonStyle]
	SizeStr  util.Resolvable[context.ActionContext, ButtonSize]
}

func NewButtonResolvable(name string) *ButtonResolvable {
	return &ButtonResolvable{}
}

// Setters
func (br *ButtonResolvable) Label(label string) *ButtonResolvable {
	util.SetFieldValue(&br.LabelStr, label)
	return br
}

func (br *ButtonResolvable) LabelFn(label func(ctx *context.ActionContext) string) *ButtonResolvable {
	util.SetFieldValue(&br.LabelStr, label)
	return br
}

func (br *ButtonResolvable) Icon(icon *icon.Icon) *ButtonResolvable {
	util.SetFieldValue(&br.IconObj, icon)
	return br
}

func (br *ButtonResolvable) IconFn(icon func(ctx *context.ActionContext) *icon.Icon) *ButtonResolvable {
	util.SetFieldValue(&br.IconObj, icon)
	return br
}

func (br *ButtonResolvable) ResolveToConcrete(ctx *context.ActionContext) *ButtonConcrete {
	return &ButtonConcrete{
		LabelStr: br.LabelStr.Get(ctx),
		Style:    br.StyleStr.Get(ctx),
		Size:     br.SizeStr.Get(ctx),
		Icon:     br.IconObj.Get(ctx),
	}
}

func (br *ButtonResolvable) ResolveToComponent(writer http.ResponseWriter, request *http.Request) templ.Component {
	return bootstrap.ResolveToComponentSafe[ButtonResolvable](
		writer, request, resolvers.ButtonResolver, views.Button, *br,
	)
}
