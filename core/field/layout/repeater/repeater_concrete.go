package repeater

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type RepeaterConcrete struct {
	*field.BaseFormFieldLayoutConcrete
	ReorderableBool bool
	DeletableBool   bool
	DuplicableBool  bool
	CollapsibleBool bool
	MinCount        int
	MaxCount        int
	ItemIDs         []string
	// LiveRoute is the fully-resolved URL the front-end POSTs to when add /
	// delete / reorder fires. Computed in the resolver from the form's
	// slug + panel path so the templ can drop it straight into hx-post.
	LiveRoute string
}

func NewRepeaterConcrete(name string) *RepeaterConcrete {
	return &RepeaterConcrete{
		BaseFormFieldLayoutConcrete: field.NewBaseFormFieldLayoutConcrete(name),
	}
}

func (g *RepeaterConcrete) GetFields() []field.IField {
	return g.Fields
}

func (g *RepeaterConcrete) GetSchema() []field.IField {
	return g.Fields
}

// SetFields attaches the resolved cards and hides the per-card controls the
// repeater doesn't have, and those the server would reject at the current
// count: remove at MinCount, duplicate at MaxCount. A rejected structural
// command is re-sent by the client with every later request, so a button that
// is sure to fail leaves the form stuck until it is reloaded.
func (g *RepeaterConcrete) SetFields(fields []field.IField) {
	g.BaseFormFieldLayoutConcrete.SetFields(fields)
	canRemove := g.CanRemove()
	canDuplicate := g.CanDuplicate() && g.CanAdd()
	for _, f := range fields {
		if card, ok := f.(*RepeaterCardConcrete); ok {
			card.ReorderableBool = card.ReorderableBool && g.ReorderableBool
			card.CollapsibleBool = card.CollapsibleBool && g.CollapsibleBool
			card.DeletableBool = card.DeletableBool && canRemove
			card.DuplicableBool = card.DuplicableBool && canDuplicate
		}
	}
}

func (g *RepeaterConcrete) IsRepeaterStateLayout() {}

func (g *RepeaterConcrete) RepeaterStatePath() string {
	return g.GetName()
}

func (g *RepeaterConcrete) RepeaterStateItemIDs() []string {
	return append([]string(nil), g.ItemIDs...)
}

func (g *RepeaterConcrete) SetRepeaterStateItemIDs(itemIDs []string) {
	g.ItemIDs = append([]string(nil), itemIDs...)
	for index, item := range g.Fields {
		card, ok := item.(interface{ SetRepeaterItemID(string) })
		if !ok || index >= len(itemIDs) {
			continue
		}
		card.SetRepeaterItemID(itemIDs[index])
	}
}

func (g *RepeaterConcrete) RepeaterStateCanAdd() bool {
	return g.CanAdd()
}

func (g *RepeaterConcrete) RepeaterStateCanRemove() bool {
	return g.CanRemove()
}

func (g *RepeaterConcrete) RepeaterStateCanDuplicate() bool {
	return g.CanDuplicate()
}

func (g *RepeaterConcrete) RepeaterStateCanReorder() bool {
	return !g.DisabledBool && g.ReorderableBool
}

func (g *RepeaterConcrete) RepeaterStateMinCount() int {
	return g.MinCount
}

func (g *RepeaterConcrete) RepeaterStateMaxCount() int {
	return g.MaxCount
}

// CanAdd reports whether the front-end should render the "add" button. Driven
// by MaxCount so we don't let the user push past the limit client-side; the
// server-side normalization also enforces the cap, this is just UX.
func (g *RepeaterConcrete) CanAdd() bool {
	if g.DisabledBool {
		return false
	}
	return g.MaxCount < 0 || len(g.Fields) < g.MaxCount
}

func (g *RepeaterConcrete) CanRemove() bool {
	if g.DisabledBool || !g.DeletableBool {
		return false
	}
	return len(g.Fields) > g.MinCount
}

// CanDuplicate reports whether the front-end should render the "duplicate"
// button for each card.
func (g *RepeaterConcrete) CanDuplicate() bool {
	return !g.DisabledBool && g.DuplicableBool
}

func (r *RepeaterConcrete) Component() templ.Component {
	if r.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveViewFromConcrete(viewname.Repeater, r)
}
