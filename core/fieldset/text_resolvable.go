package fieldset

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

type TextResolvable[Context context.CustomContext] struct {
	PrefixIconObj  util.Resolvable[Context, *icon.Icon]
	TextStr        util.Resolvable[Context, string]
	PostfixIconObj util.Resolvable[Context, *icon.Icon]
}

func NewTextResolvable[Context context.CustomContext](text string) *TextResolvable[Context] {
	return &TextResolvable[Context]{
		TextStr: util.Resolvable[Context, string]{StaticValue: text},
	}
}

func (t *TextResolvable[Context]) ResolveToConcrete(context Context) *TextConcrete {
	return &TextConcrete{
		PrefixIconObj:  t.PrefixIconObj.Get(context),
		TextStr:        t.TextStr.Get(context),
		PostfixIconObj: t.PostfixIconObj.Get(context),
	}
}

func (t *TextResolvable[Context]) ResolveToComponent(writer http.ResponseWriter, request *http.Request) templ.Component {
	return bootstrap.ResolveToComponentSafe[TextResolvable[Context]](
		writer, request, resolvers.TextResolver, views.TextFieldSet, *t,
	)
}
