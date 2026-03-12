package stats

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/tools"
)

type StatResolvable struct {
	Name        string
	Title       tools.Resolvable[*ctxWidget.Widget, string]
	Description tools.Resolvable[*ctxWidget.Widget, string]
	Icon        tools.Resolvable[*ctxWidget.Widget, *icon.Icon]
}

func NewStatResolvable(name string) *StatResolvable {
	return &StatResolvable{
		Name: name,
	}
}

func (rs *StatResolvable) SetTitle(title any) *StatResolvable {
	tools.SetFieldValue(&rs.Title, title)
	return rs
}

func (rs *StatResolvable) SetDescription(description any) *StatResolvable {
	tools.SetFieldValue(&rs.Description, description)
	return rs
}

func (rs *StatResolvable) SetIcon(icon any) *StatResolvable {
	tools.SetFieldValue(&rs.Icon, icon)
	return rs
}

func (rs *StatResolvable) Resolve(ctx *ctxWidget.Widget) *StatConcrete {
	return bootstrap.MustResolveConcreteWithContext[*StatResolvable, *StatConcrete, *ctxWidget.Widget](
		ctx, resolvers.StatResolver, rs,
	)
}
