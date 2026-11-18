package filters

import (
	"maps"

	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/tools"
)

// FilterFieldResolvable is the resolvable counterpart of FilterField. Each
// presentational property is a Resolvable over the table's column context, so
// it can be a static value or a per-request callback. Resolve produces the
// concrete FilterField the renderer/driver consume — mirroring how form field
// resolvables resolve into their concrete form before rendering.
type FilterFieldResolvable struct {
	ID              string
	NameStr         string
	LabelStr        tools.Resolvable[*ctxDriver.Column, string]
	TooltipStr      tools.Resolvable[*ctxDriver.Column, string]
	DescriptionStr  tools.Resolvable[*ctxDriver.Column, string]
	DefaultValueArr tools.Resolvable[*ctxDriver.Column, []string]
	RequiredBool    tools.Resolvable[*ctxDriver.Column, bool]
	ReadOnlyBool    tools.Resolvable[*ctxDriver.Column, bool]
	DisabledBool    tools.Resolvable[*ctxDriver.Column, bool]
	InlineBool      tools.Resolvable[*ctxDriver.Column, bool]
	HiddenBool      tools.Resolvable[*ctxDriver.Column, bool]
	AttributesMap   tools.Resolvable[*ctxDriver.Column, map[string]any]
}

func NewFilterFieldResolvable(name string) *FilterFieldResolvable {
	return &FilterFieldResolvable{
		ID:       "filter-" + name,
		NameStr:  name,
		LabelStr: tools.Resolvable[*ctxDriver.Column, string]{IsStatic: true, StaticValue: name},
	}
}

// Resolve converts the resolvable field config into its concrete form using the
// supplied column context.
func (ff *FilterFieldResolvable) Resolve(ctx *ctxDriver.Column) *FilterField {
	// Copy: concrete filters add their Alpine bindings to this map while
	// rendering, and a static map is shared by every request.
	attrs := maps.Clone(ff.AttributesMap.Get(ctx))
	if attrs == nil {
		attrs = make(map[string]any)
	}
	label := ff.LabelStr.Get(ctx)
	if label == "" {
		label = ff.NameStr
	}
	return &FilterField{
		ID:                 ff.ID,
		NameStr:            ff.NameStr,
		ValueArr:           []string{},
		DefaultValueArr:    ff.DefaultValueArr.Get(ctx),
		LabelStr:           label,
		TooltipStr:         ff.TooltipStr.Get(ctx),
		DescriptionStr:     ff.DescriptionStr.Get(ctx),
		RequiredBool:       ff.RequiredBool.Get(ctx),
		ReadOnlyBool:       ff.ReadOnlyBool.Get(ctx),
		DisabledBool:       ff.DisabledBool.Get(ctx),
		InlineBool:         ff.InlineBool.Get(ctx),
		AttributesMap:      attrs,
		ValidationMessages: []string{},
		HiddenBool:         ff.HiddenBool.Get(ctx),
	}
}

// Clone returns a shallow copy suitable for reuse across requests.
func (ff *FilterFieldResolvable) Clone() *FilterFieldResolvable {
	cp := *ff
	return &cp
}
