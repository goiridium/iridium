package panel

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/page/new/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)
import "github.com/iridiumgo/iridium/core/context"

type PanelTablePage[T any] struct {
	PanelPageResolvable
	table.TablePageResolvable[T]
}

func (ptp *PanelTablePage[T]) Resolve(ctx *context.PanelPageContext) *PanelPageInstance {
	return bootstrap.MustResolveConcreteWithContext[*PanelTablePage[T], *PanelPageInstance, *context.PanelPageContext](
		ctx, resolvers.TablePanelPageResolver, ptp,
	)
}

func (ptp *PanelTablePage[T]) RegisterRoutes(mux wrapper.IMux) {
	ptp.PanelPageResolvable.RegisterRoutes(mux)
}
