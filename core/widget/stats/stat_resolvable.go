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
	Title       util.Resolvable[*context.Widget, string]
	Description util.Resolvable[*context.Widget, string]
	Icon        util.Resolvable[*context.Widget, *icon.Icon]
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

func (rs *StatResolvable) Resolve(ctx *context.Widget) *StatConcrete {
	return bootstrap.MustResolveConcreteWithContext[*StatResolvable, *StatConcrete, *context.Widget](
		ctx, resolvers.StatResolver, rs,
	)
}
