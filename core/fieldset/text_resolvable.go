package fieldset

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type TextResolvable[Context context.CustomContext] struct {
	PrefixIconObj  util.Resolvable[Context, *icon.Icon]
	TextStr        util.Resolvable[Context, string]
	PostfixIconObj util.Resolvable[Context, *icon.Icon]
	AttributesMap  util.Resolvable[Context, map[string]any]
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

func (t *TextResolvable[Context]) ResolveToComponent(ctx Context) templ.Component {
	return bootstrap.MustResolveComponentFromResolvableWithContext[*TextResolvable[Context], *TextConcrete, Context](
		ctx, resolvers.TextResolver, views.TextFieldSet, t,
	)
}

func (t *TextResolvable[Context]) ISetAttributes(attributes map[string]any) {
	util.SetFieldValue(&t.AttributesMap, attributes)
}
