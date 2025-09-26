package stats

import (
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/util"
)

type StatResolvable struct {
	Name        string
	Title       util.Resolvable[*context.WidgetContext, string]
	Description util.Resolvable[*context.WidgetContext, string]
	Icon        util.Resolvable[*context.WidgetContext, *icon.Icon]
}

func NewStatResolvable(name string) *StatResolvable {
	return &StatResolvable{
		Name: name,
	}
}

func (rs *StatResolvable) SetTitle(title any) *StatResolvable {
	util.SetFieldValue(&rs.Title, title)
	return rs
}

func (rs *StatResolvable) SetDescription(description any) *StatResolvable {
	util.SetFieldValue(&rs.Description, description)
	return rs
}

func (rs *StatResolvable) SetIcon(icon any) *StatResolvable {
	util.SetFieldValue(&rs.Icon, icon)
	return rs
}

func (rs *StatResolvable) Resolve(ctx *context.WidgetContext) *StatConcrete {
	return bootstrap.MustResolveConcreteWithContext[*StatResolvable, *StatConcrete, *context.WidgetContext](
		ctx, resolvers.StatResolver, rs,
	)
}
