package stats

import (
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type StatResolvable struct {
	Name           string
	TitleStr       tools.Resolvable[*ctxWidget.Widget, string]
	DescriptionStr tools.Resolvable[*ctxWidget.Widget, string]
	IconObj        tools.Resolvable[*ctxWidget.Widget, *icon.Icon]
}

func NewStatResolvable(name string) *StatResolvable {
	RegisterStatResolvers()
	return &StatResolvable{
		Name: name,
	}
}

// Title sets a static title string for this stat.
func (rs *StatResolvable) Title(title string) *StatResolvable {
	tools.SetFieldValue(&rs.TitleStr, title)
	return rs
}

// TitleFn sets the title via a context-resolved callback.
func (rs *StatResolvable) TitleFn(fn func(ctx *ctxWidget.Widget) string) *StatResolvable {
	tools.SetFieldValue(&rs.TitleStr, fn)
	return rs
}

// Description sets a static description (typically the displayed value) for this stat.
func (rs *StatResolvable) Description(description string) *StatResolvable {
	tools.SetFieldValue(&rs.DescriptionStr, description)
	return rs
}

// DescriptionFn sets the description via a context-resolved callback.
func (rs *StatResolvable) DescriptionFn(fn func(ctx *ctxWidget.Widget) string) *StatResolvable {
	tools.SetFieldValue(&rs.DescriptionStr, fn)
	return rs
}

// Icon sets a static icon for this stat.
func (rs *StatResolvable) Icon(i *icon.Icon) *StatResolvable {
	tools.SetFieldValue(&rs.IconObj, i)
	return rs
}

// IconFn sets the icon via a context-resolved callback.
func (rs *StatResolvable) IconFn(fn func(ctx *ctxWidget.Widget) *icon.Icon) *StatResolvable {
	tools.SetFieldValue(&rs.IconObj, fn)
	return rs
}

func (rs *StatResolvable) Resolve(ctx *ctxWidget.Widget) *StatConcrete {
	return registry.MustResolveConcreteWithContext[*StatResolvable, *StatConcrete, *ctxWidget.Widget](
		ctx, resolvers.StatResolver, rs,
	)
}
