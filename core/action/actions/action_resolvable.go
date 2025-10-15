package actions

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type ActionResolvable[Context context.CustomContext] struct {
	ActionRouting[Context]
	blocks.ButtonResolvable[Context]
	TextStr       util.Resolvable[Context, string]
	AttributesMap util.Resolvable[Context, map[string]any]
}

func NewActionResolvable[Context context.CustomContext](name string) *ActionResolvable[Context] {
	return &ActionResolvable[Context]{
		ActionRouting: *NewActionRouting[Context](name),
		TextStr:       util.Resolvable[Context, string]{StaticValue: name},
	}
}

func (ar *ActionResolvable[Context]) GetText(value string) {
	util.SetFieldValue(&ar.TextStr, value)
}

func (ar *ActionResolvable[Context]) Resolve(ctx Context) *ActionConcrete {
	return bootstrap.MustResolveConcreteWithContext[*ActionResolvable[Context], *ActionConcrete, Context](
		ctx, resolvers.BaseActionResolver, ar,
	)
}

func (ar *ActionResolvable[Context]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) *ActionConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*ActionResolvable[Context], *ActionConcrete, Context](
		httpWriter, httpRequest, resolvers.BaseActionResolver, ar,
	)
}
