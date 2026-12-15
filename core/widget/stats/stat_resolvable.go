package stats

import (
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/core/context/ctxwidget"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
)

type StatResolvable struct {
	Name           string
	TitleStr       tools.Resolvable[*ctxwidget.Widget, string]
	DescriptionStr tools.Resolvable[*ctxwidget.Widget, string]
	IconObj        tools.Resolvable[*ctxwidget.Widget, *icon.Icon]
}

// NewStat creates a stat. A non-empty name is shown as a footnote beneath
// its value; Title sets its label and Description its value.
func NewStat(name string) *StatResolvable {
	RegisterStatResolvers()
	return &StatResolvable{
		Name: name,
	}
}

// Title sets the stat's label, shown above its value.
func (rs *StatResolvable) Title(title string) *StatResolvable {
	tools.SetFieldValue(&rs.TitleStr, title)
	return rs
}

// TitleFn sets the title via a context-resolved callback.
func (rs *StatResolvable) TitleFn(fn func(ctx *ctxwidget.Widget) (string, error)) *StatResolvable {
	tools.SetFieldValue(&rs.TitleStr, fn)
	return rs
}

// Description sets the stat's value, shown large beneath its title and
// counted up when it is a number.
func (rs *StatResolvable) Description(description string) *StatResolvable {
	tools.SetFieldValue(&rs.DescriptionStr, description)
	return rs
}

// DescriptionFn sets the description via a context-resolved callback.
func (rs *StatResolvable) DescriptionFn(fn func(ctx *ctxwidget.Widget) (string, error)) *StatResolvable {
	tools.SetFieldValue(&rs.DescriptionStr, fn)
	return rs
}

// Icon sets a static icon for this stat.
func (rs *StatResolvable) Icon(i *icon.Icon) *StatResolvable {
	tools.SetFieldValue(&rs.IconObj, i)
	return rs
}

// IconFn sets the icon via a context-resolved callback.
func (rs *StatResolvable) IconFn(fn func(ctx *ctxwidget.Widget) (*icon.Icon, error)) *StatResolvable {
	tools.SetFieldValue(&rs.IconObj, fn)
	return rs
}

func (rs *StatResolvable) Resolve(ctx *ctxwidget.Widget) *StatConcrete {
	return registry.MustResolveConcreteWithContext[*StatResolvable, *StatConcrete, *ctxwidget.Widget](
		ctx, resolvers.StatResolver, rs,
	)
}
