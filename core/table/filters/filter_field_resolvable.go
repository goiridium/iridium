package filters

import (
	"maps"

	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/words"
)

// FilterFieldResolvable is the resolvable counterpart of FilterField. Each
// presentational property is a Resolvable over the table's column context, so
// it can be a static value or a per-request callback. Resolve produces the
// concrete FilterField the renderer/driver consume — mirroring how form field
// resolvables resolve into their concrete form before rendering.
type FilterFieldResolvable struct {
	ID              string
	NameStr         string
	LabelStr        tools.Resolvable[*ctxdriver.Column, string]
	TooltipStr      tools.Resolvable[*ctxdriver.Column, string]
	DescriptionStr  tools.Resolvable[*ctxdriver.Column, string]
	DefaultValueArr tools.Resolvable[*ctxdriver.Column, []string]
	RequiredBool    tools.Resolvable[*ctxdriver.Column, bool]
	ReadOnlyBool    tools.Resolvable[*ctxdriver.Column, bool]
	DisabledBool    tools.Resolvable[*ctxdriver.Column, bool]
	InlineBool      tools.Resolvable[*ctxdriver.Column, bool]
	HiddenBool      tools.Resolvable[*ctxdriver.Column, bool]
	AttributesMap   tools.Resolvable[*ctxdriver.Column, map[string]any]
}

func NewFilterFieldResolvable(name string) *FilterFieldResolvable {
	return &FilterFieldResolvable{
		ID:       "filter-" + name,
		NameStr:  name,
		LabelStr: tools.Resolvable[*ctxdriver.Column, string]{IsStatic: true, StaticValue: words.Label(name)},
	}
}

// Resolve converts the resolvable field config into its concrete form using the
// supplied column context.
func (ff *FilterFieldResolvable) Resolve(ctx *ctxdriver.Column) *FilterField {
	// Copy: concrete filters add their Alpine bindings to this map while
	// rendering, and a static map is shared by every request.
	attrs := maps.Clone(ff.AttributesMap.Get(ctx))
	if attrs == nil {
		attrs = make(map[string]any)
	}
	label := ff.LabelStr.Get(ctx)
	if label == "" {
		label = words.Label(ff.NameStr)
	}
	return &FilterField{
		ID:                 filterFieldID(ff.ID, ff.NameStr, ctx),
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

// filterFieldID is the filter's id within its table. Two tables on one page
// often share a filter, and a select finds its label by id, so a click on one
// table's label reached the other table's select.
func filterFieldID(id, name string, ctx *ctxdriver.Column) string {
	if ctx == nil || ctx.TableFEID == "" || id != "filter-"+name {
		return id
	}
	return fieldutil.SanitizeNameToID("filter-" + ctx.TableFEID + "-" + name)
}

// Clone returns a shallow copy suitable for reuse across requests.
func (ff *FilterFieldResolvable) Clone() *FilterFieldResolvable {
	cp := *ff
	return &cp
}
