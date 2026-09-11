package repeater

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/form/formConfig"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/tools"
)

// RepeaterResolvable renders repeating card sub-forms that round-trip into a
// Go slice or fixed array on the model. Fixed arrays should use FixedCount so
// the UI cannot add or remove elements the model cannot represent.
//
// RepeaterResolvable implements field.IDataShapingLayout: its cards inject a
// "<Name>[<i>]" segment into descendants' data paths, so it cannot be nested
// inside another repeater's Schema (the card-stamping closure captures the
// original instance and would produce stale parent chains when deep-copied).
// Presentational layouts (FormFieldSet, FormCard, FormTabs, FormGrid,
// FormWizard, …) are data-transparent and ARE allowed inside a repeater.
type RepeaterResolvable[T core.Model] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	ReorderableBool   tools.Resolvable[*ctxForm.Field[T], bool]
	DeletableBool     tools.Resolvable[*ctxForm.Field[T], bool]
	DuplicableBool    tools.Resolvable[*ctxForm.Field[T], bool]
	CollapsibleBool   tools.Resolvable[*ctxForm.Field[T], bool]
	MaxCardCount      tools.Resolvable[*ctxForm.FormSubmit[T], int]
	MinCardCount      tools.Resolvable[*ctxForm.FormSubmit[T], int]
	originalFieldsArr []field.IFormFieldResolvable[T]
}

func NewRepeaterResolvable[T core.Model](name string) *RepeaterResolvable[T] {
	RegisterRepeaterResolvers[T]()
	rr := &RepeaterResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
		MaxCardCount:                  tools.Resolvable[*ctxForm.FormSubmit[T], int]{StaticValue: 100, IsStatic: true},
		MinCardCount:                  tools.Resolvable[*ctxForm.FormSubmit[T], int]{StaticValue: 0, IsStatic: true},
	}

	// Repeaters are always live - the front-end fires repeater-update events
	// that drive add / delete / reorder through the live cycle.
	tools.SetFieldValue(&rr.LiveBool, true)

	return rr
}

// Label sets the repeater header text. An empty label removes the header.
func (rg *RepeaterResolvable[T]) Label(value string) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.LabelStr, value)
	return rg
}

// LabelFn is the per-request variant of Label.
func (rg *RepeaterResolvable[T]) LabelFn(value func(ctx *ctxForm.Field[T]) string) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.LabelStr, value)
	return rg
}

// Reorderable shows a drag handle on each card and lets the user reorder
// them. The new order is submitted as a hidden Order[] array which the
// repeater applies in normalizeRepeaterData before the form re-renders.
func (rg *RepeaterResolvable[T]) Reorderable() *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.ReorderableBool, true)
	return rg
}

// ReorderableFn is the per-request variant - useful when reorder should
// only be available to certain users or in certain modes.
func (rg *RepeaterResolvable[T]) ReorderableFn(reorderable func(ctx *ctxForm.Field[T]) bool) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.ReorderableBool, reorderable)
	return rg
}

// Deletable shows a delete button on each card. Deleting fires an
// iridium:repeater-update event; normalizeRepeaterData compacts the gap
// from the deleted index, and the form re-renders with N-1 cards. Pair
// with MinCount to keep at least one card on screen.
func (rg *RepeaterResolvable[T]) Deletable() *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.DeletableBool, true)
	return rg
}

// DeletableFn is the per-request variant of Deletable.
func (rg *RepeaterResolvable[T]) DeletableFn(deleteable func(ctx *ctxForm.Field[T]) bool) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.DeletableBool, deleteable)
	return rg
}

// Duplicable shows a duplicate button on each card. Duplicating copies the
// card's current values into a new card.
func (rg *RepeaterResolvable[T]) Duplicable() *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.DuplicableBool, true)
	return rg
}

// DuplicableFn is the per-request variant of Duplicable.
func (rg *RepeaterResolvable[T]) DuplicableFn(duplicable func(ctx *ctxForm.Field[T]) bool) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.DuplicableBool, duplicable)
	return rg
}

// MaxCount caps the number of cards. Once reached, the Add button is
// hidden client-side AND the server clamps card count in
// normalizeRepeaterData (defence-in-depth - a hand-crafted POST with
// extra cards still gets trimmed).
func (rg *RepeaterResolvable[T]) MaxCount(count int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.MaxCardCount, count)
	return rg
}

// MaxCountFn is the per-request variant of MaxCount.
func (rg *RepeaterResolvable[T]) MaxCountFn(count func(ctx *ctxForm.FormSubmit[T]) int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.MaxCardCount, count)
	return rg
}

// MinCount sets the minimum number of cards that must always be present.
// Used to guarantee at least one card on initial render even when the
// model's slice is nil or empty, and to stop the user from deleting the
// last card.
func (rg *RepeaterResolvable[T]) MinCount(count int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.MinCardCount, count)
	return rg
}

// MinCountFn is the per-request variant of MinCount.
func (rg *RepeaterResolvable[T]) MinCountFn(count func(ctx *ctxForm.FormSubmit[T]) int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.MinCardCount, count)
	return rg
}

// FixedCount keeps the repeater at exactly count cards.
func (rg *RepeaterResolvable[T]) FixedCount(count int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.MinCardCount, count)
	tools.SetFieldValue(&rg.MaxCardCount, count)
	return rg
}

// FixedCountFn resolves the exact card count for each request.
func (rg *RepeaterResolvable[T]) FixedCountFn(count func(ctx *ctxForm.FormSubmit[T]) int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.MinCardCount, count)
	tools.SetFieldValue(&rg.MaxCardCount, count)
	return rg
}

// Collapsible adds a chevron toggle on each card so users can fold
// individual cards down to a header summary. Collapsed state is purely
// client-side - it doesn't survive a re-render of the form.
func (rg *RepeaterResolvable[T]) Collapsible() *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.CollapsibleBool, true)
	return rg
}

// CollapsibleFn is the per-request variant of Collapsible.
func (rg *RepeaterResolvable[T]) CollapsibleFn(collapsible func(ctx *ctxForm.Field[T]) bool) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.CollapsibleBool, collapsible)
	return rg
}

// SetFormRoute overrides BaseFormFieldLayoutResolvable.SetFormRoute to also
// propagate the slug resolver to the repeater's template fields
// (originalFieldsArr).  The repeater bypasses SetSchemaArr (it builds its
// schema dynamically in buildCardForIndex), so schemaChildren is always empty
// and the base propagation would not reach the templates.  Setting the resolver
// directly on the templates means every copy produced by buildCardForIndex
// inherits the correct SlugResolver via Copy(), without requiring a mutation
// in SchemaArrResolutionMutations.
func (rr *RepeaterResolvable[T]) SetFormRoute(fn routes.SlugResolver) {
	rr.BaseFormFieldLayoutResolvable.SetFormRoute(fn)
	for _, f := range rr.originalFieldsArr {
		f.SetFormRoute(fn)
	}
}

// IsDataShapingLayout marks the repeater as a data-shaping layout so the
// nested-layout guard in Schema can distinguish it from presentational
// layouts. See field.IDataShapingLayout.
func (rr *RepeaterResolvable[T]) IsDataShapingLayout() {}

func (rr *RepeaterResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	copied := &RepeaterResolvable[T]{
		BaseFormFieldLayoutResolvable: rr.BaseFormFieldLayoutResolvable.Copy(),
		ReorderableBool:               rr.ReorderableBool,
		DeletableBool:                 rr.DeletableBool,
		DuplicableBool:                rr.DuplicableBool,
		CollapsibleBool:               rr.CollapsibleBool,
		MaxCardCount:                  rr.MaxCardCount,
		MinCardCount:                  rr.MinCardCount,
		originalFieldsArr:             rr.originalFieldsArr,
	}
	// Rebuild the dynamic schema closure so card generation is bound to the
	// request-scoped repeater copy rather than the registered definition.
	if rr.originalFieldsArr != nil {
		copied.Schema(rr.originalFieldsArr...)
	}
	return copied
}

func (rg *RepeaterResolvable[T]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	return bootstrap.MustResolveConcreteWithContext[*RepeaterResolvable[T], *RepeaterConcrete, *ctxForm.Field[T]](
		ctx, resolvers.RepeaterResolver, rg,
	)
}

// Schema defines the per-card sub-form. The fields you pass here are deep-
// copied for each card on every form resolution, with their HTML names
// rewritten so they round-trip into a slice or fixed array on the model.
//
// Presentational layouts (FormFieldSet, FormCard, FormTabs, FormGrid,
// FormWizard, …) are fully supported inside a repeater. Because they are
// data-transparent (their DataSegmentStr is ""), descendants' data paths
// pass straight through them, so a child input named "Name" in card 0 of
// repeater "Items" ends up with HTML name "Items[0].Name" regardless of how
// many presentational layouts wrap it — exactly what gorilla/form needs to
// round-trip the slice.
//
// Data-shaping layouts (i.e. another repeater) cannot currently be nested
// inside a Schema. The repeater's card-stamping closure captures the
// original instance, so a deep-copied nested repeater would stamp cards
// parented to the original — producing stale parent chains and wrong data
// paths. This restriction is enforced by the IDataShapingLayout marker.
func (rg *RepeaterResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *RepeaterResolvable[T] {
	if name := findNestedDataShapingLayout[T](fields); name != "" {
		panic(fmt.Sprintf(
			"Repeaters cannot contain nested data-shaping layouts (e.g. another repeater) - "+
				"field '%s' is a data-shaping layout. Nested repeaters are not yet supported. "+
				"Presentational layouts (FormFieldSet, FormCard, FormTabs, FormGrid, FormWizard) ARE allowed.",
			name,
		))
	}

	rg.originalFieldsArr = fields

	// Eagerly wire actionable carriers so live actions on inner fields are
	// reachable even before any card is generated. Without this the form's
	// action tree never sees the repeater's children.
	for _, f := range fields {
		rg.Actionable.SubActionable(f.GetActionable())
	}

	tools.SetFieldValue(&rg.SchemaArr, func(ctx *ctxForm.FormSubmit[T]) []field.IFormFieldResolvable[T] {
		// Step 1: normalize the data so card indices are 0..N-1 contiguous.
		// This collapses gaps left by deletions and applies any Order[]
		// reorder permutation submitted by the front-end.
		min := rg.MinCardCount.Get(ctx)
		max := rg.MaxCardCount.Get(ctx)
		count := normalizeRepeaterData(ctx.Data, rg.GetName(), min, max)

		// Step 2: stamp out N cards.
		finalFields := make([]field.IFormFieldResolvable[T], 0, count)
		for i := 0; i < count; i++ {
			finalFields = append(finalFields, rg.buildCardForIndex(i))
		}
		return finalFields
	})
	rg.SetSchemaMap()
	return rg
}

// buildCardForIndex generates a fully-wired card for the given index by
// deep-copying the user-defined schema. The card's parent is the
// repeater; the children's parent is the card. Path computation is
// fully automatic from there.
func (rg *RepeaterResolvable[T]) buildCardForIndex(i int) *RepeaterCardResolvable[T] {
	cardName := fmt.Sprintf("[%d]", i)

	// Copy each user-defined field - fresh copies whose path caches are
	// empty (see BaseFieldResolvable.Copy), so they re-derive paths from
	// the new tree position they're about to be planted in.
	newFields := make([]field.IFormFieldResolvable[T], 0, len(rg.originalFieldsArr))
	for _, f := range rg.originalFieldsArr {
		newField := f.Copy()
		// Apply schema-level mutations (model driver, slug resolver, etc.)
		for _, x := range rg.SchemaArrResolutionMutations {
			newField = x(newField)
		}
		// Apply form-level mutations (model driver injection from FormDefinition)
		for _, x := range rg.BaseFormFieldLayoutResolvable.SchemaArrResolutionMutations {
			newField = x(newField)
		}
		newFields = append(newFields, newField)
	}

	rcr := NewRepeaterCardResolvable[T](cardName)
	rcr.SchemaColumnsArr = rg.SchemaColumnsArr
	// SetCardPosition stamps both Index/RepeaterNameStr AND the data
	// segment "<RepeaterName>[<Index>]" - the latter is what the path
	// walk reads when descendants ask for their data path.
	rcr.SetCardPosition(rg.GetName(), i)
	rcr.ReorderableBool = rg.ReorderableBool
	rcr.DeletableBool = rg.DeletableBool
	rcr.DuplicableBool = rg.DuplicableBool
	rcr.CollapsibleBool = rg.CollapsibleBool
	rcr.DisabledBool = rg.DisabledBool
	// Plant the card under the repeater BEFORE attaching its schema -
	// children setting their ParentLayout to the card will then see a
	// card that already knows its position in the tree, so any lazy
	// path computation that the schema's mutations trigger reads the
	// correct ancestry from the start.
	rcr.SetParentLayout(rg.BaseFormFieldLayoutResolvable)
	rcr.Schema(newFields...)
	return rcr
}

// normalizeRepeaterData rewrites url.Values in place so that all keys
// belonging to this repeater have contiguous, zero-based indices. It
// also applies any Order[] permutation supplied by the front-end (drag
// reorder). Returns the final card count, clamped to [min, max].
//
// In the unified path model there's exactly one key shape - the gorilla
// data path - regardless of whether the data came from a model-encode
// (fill) or a form submission (live / action). The key always contains
// "<RepeaterName>[<idx>]." somewhere; the bracket is what we key off
// of. Layout prefixes from FormTabs / FormFieldSet / etc. don't appear
// in the data path because those layouts are data-transparent.
//
// Nested-repeater note: when a repeater sits inside another repeater,
// keys for the inner repeater carry the OUTER repeater's segment as a
// prefix (e.g. "Orders[0].Lines[2].SKU"). The inner repeater's
// normalize matches keys by its OWN name+bracket pattern, so the outer
// prefix passes through unchanged.
//
// Edge cases:
//   - If neither _Count nor data keys are present, count starts at 0 and
//     is bumped to MinCount when needed (so empty edits show MinCount cards).
//   - When the front-end requests MORE cards than there is data for
//     (e.g. the "add" button just bumped _Count), the trailing slots
//     emit as fresh empty cards.
func normalizeRepeaterData(data url.Values, name string, minCount, maxCount int) int {
	if data == nil {
		if minCount > 0 {
			return clamp(minCount, minCount, maxCount)
		}
		return 0
	}

	countKey := name + "._Count"
	orderKey := name + ".Order[]"

	// 1. Walk all keys that belong to this repeater and pull out their
	//    OLD index. ownsKey returns false for unrelated form fields.
	seenIdx := map[int]bool{}
	for k := range data {
		if k == countKey || k == orderKey {
			continue
		}
		idx, ok := extractRepeaterIndex(k, name)
		if !ok {
			continue
		}
		seenIdx[idx] = true
	}

	// 2. Default sequencing is ascending old-index order.
	oldOrder := make([]int, 0, len(seenIdx))
	for idx := range seenIdx {
		oldOrder = append(oldOrder, idx)
	}
	sort.Ints(oldOrder)

	// 3. Honor Order[] from drag-reorder if the front-end sent one.
	if vals, ok := data[orderKey]; ok && len(vals) > 0 {
		desired := make([]int, 0, len(vals))
		seenInOrder := map[int]bool{}
		for _, v := range vals {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				continue
			}
			if seenInOrder[n] {
				continue
			}
			seenInOrder[n] = true
			desired = append(desired, n)
		}
		// Defensive: append any old indices the Order[] omitted, so we
		// don't silently lose data the front-end forgot to mention.
		for _, idx := range oldOrder {
			if !seenInOrder[idx] {
				desired = append(desired, idx)
			}
		}
		oldOrder = desired
		delete(data, orderKey)
	}

	// 4. _Count is authoritative when present (covers "add" where the
	//    new card has no data keys yet). Otherwise infer from data.
	count := len(oldOrder)
	if vals, ok := data[countKey]; ok && len(vals) > 0 {
		if n, err := strconv.Atoi(vals[0]); err == nil && n >= 0 {
			count = n
		}
	}
	count = clamp(count, minCount, maxCount)

	// 5. Drop trailing old indices that fall past the clamped count.
	if count < len(oldOrder) {
		oldOrder = oldOrder[:count]
	}

	// 6. Build a remap (oldIdx -> newIdx) and rewrite all matching keys
	//    in place. Because there's only one path shape now (the gorilla
	//    data path), rewriting is a single targeted replacement of
	//    "<name>[<oldIdx>]" with "<name>[<newIdx>]" - no canonicalization
	//    of two formats needed.
	remap := make(map[int]int, len(oldOrder))
	for newIdx, oldIdx := range oldOrder {
		remap[oldIdx] = newIdx
	}
	rewritten := url.Values{}
	for k, v := range data {
		if k == countKey {
			continue
		}
		idx, owned := extractRepeaterIndex(k, name)
		if !owned {
			rewritten[k] = v
			continue
		}
		newIdx, kept := remap[idx]
		if !kept {
			// Old index that didn't survive the permutation - was deleted.
			continue
		}
		rewritten[remapRepeaterKey(k, name, idx, newIdx)] = v
	}

	// 7. Replace the original data in place. We can't reassign the map
	//    header (caller holds a reference), so clear-then-copy.
	for k := range data {
		if k == countKey || isRepeaterKey(k, name) {
			delete(data, k)
		}
	}
	for k, v := range rewritten {
		data[k] = v
	}
	data[countKey] = []string{strconv.Itoa(count)}
	return count
}

// extractRepeaterIndex pulls the card index out of a repeater field's
// data-path key. The key always contains "<name>[<n>]." (e.g.
// "Items[0].Name" for a top-level repeater, "Orders[0].Lines[2].SKU"
// for the inner repeater of a nested pair) - we scan for that pattern
// anywhere in the key so an outer repeater's prefix doesn't trip the
// inner repeater up.
//
// Edge-case guard: the bracket pattern must sit at a segment boundary
// (start of key, or right after "."), so a field literally named
// "MyItems" doesn't match a query for "Items".
func extractRepeaterIndex(key, name string) (int, bool) {
	needle := name + "["
	search := key
	offset := 0
	for {
		pos := strings.Index(search, needle)
		if pos < 0 {
			return 0, false
		}
		absPos := offset + pos
		if absPos > 0 {
			before := key[absPos-1]
			if before != '.' {
				search = key[absPos+1:]
				offset = absPos + 1
				continue
			}
		}
		rest := key[absPos+len(needle):]
		end := strings.Index(rest, "]")
		if end <= 0 {
			return 0, false
		}
		n, err := strconv.Atoi(rest[:end])
		if err != nil || n < 0 {
			search = key[absPos+1:]
			offset = absPos + 1
			continue
		}
		// Must be followed by "." (the boundary into a child segment)
		// or end-of-key (the repeater itself as a value, which currently
		// doesn't happen but is harmless to allow).
		tail := rest[end+1:]
		if tail == "" || strings.HasPrefix(tail, formConfig.DataPathDelimiter) {
			return n, true
		}
		search = key[absPos+1:]
		offset = absPos + 1
	}
}

// isRepeaterKey returns true if the given form-data key is one we own - i.e.
// we should clear it out before writing the rewritten map back.
func isRepeaterKey(key, name string) bool {
	_, ok := extractRepeaterIndex(key, name)
	return ok
}

// remapRepeaterKey substitutes a new index into the FIRST "<name>[<n>]"
// occurrence in key. Because there's now exactly one bracket marker per
// repeater per key (no more "::[i]::<name>[i]." duplication), the rewrite
// is a single targeted replacement rather than a global one.
func remapRepeaterKey(key, name string, oldIdx, newIdx int) string {
	from := fmt.Sprintf("%s[%d]", name, oldIdx)
	to := fmt.Sprintf("%s[%d]", name, newIdx)
	return strings.Replace(key, from, to, 1)
}

// findNestedDataShapingLayout recursively walks the given fields (and any
// presentational layouts they contain) looking for a data-shaping layout
// (i.e. a layout that implements field.IDataShapingLayout, such as another
// repeater). It returns the offending field's name, or "" if none is found.
//
// Walking is safe even with a nil context because presentational layouts'
// SchemaArr closure (set by SetSchemaArr) never dereferences the context —
// it simply returns the original child slice. Data-shaping layouts are
// caught by the marker check before GetFields is ever called on them, so
// their context-dependent closure is never invoked here.
func findNestedDataShapingLayout[T core.Model](fields []field.IFormFieldResolvable[T]) string {
	for _, f := range fields {
		if _, ok := f.(field.IDataShapingLayout); ok {
			return f.GetName()
		}
		if layout, ok := f.(field.IFormFieldLayoutResolvable[T]); ok {
			if name := findNestedDataShapingLayout[T](layout.GetFields(nil)); name != "" {
				return name
			}
		}
	}
	return ""
}

func clamp(v, min, max int) int {
	if min < 0 {
		min = 0
	}
	if max < min {
		max = min
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// SchemaColumnsFixed allows you to set a fixed column span for your layout's grid (which contains your fields).
func (rg *RepeaterResolvable[T]) SchemaColumnsFixed(columns int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, fieldUtil.ColumnSpanFixed(columns))
	return rg
}

// SchemaColumnsFixedFn is a callback wrapper for SchemaColumnsFixed
func (rg *RepeaterResolvable[T]) SchemaColumnsFixedFn(spans func(ctx *ctxForm.Field[T]) int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, func(ctx *ctxForm.Field[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(spans(ctx))
	})
	return rg
}

// SchemaColumns allows you to provide a map of column spans for different screen sizes for your layout's grid (which contains your fields).
// This is based on tailwind breakpoints.
func (rg *RepeaterResolvable[T]) SchemaColumns(spans map[string]int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// SchemaColumnsFn is a callback wrapper for SchemaColumns
func (rg *RepeaterResolvable[T]) SchemaColumnsFn(spans func(ctx *ctxForm.Field[T]) map[string]int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, spans)
	return rg
}

// ColumnsFixed allows you to set a fixed column span for your layout. This is for the grid/form that contains your layout.
// For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
func (rg *RepeaterResolvable[T]) ColumnsFixed(columns int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, fieldUtil.ColumnSpanFixed(columns))
	return rg
}

// ColumnsFixedFn is a callback wrapper for ColumnsFixed
func (rg *RepeaterResolvable[T]) ColumnsFixedFn(spans func(ctx *ctxForm.Field[T]) int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, func(ctx *ctxForm.Field[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(spans(ctx))
	})
	return rg
}

// ColumnSpan allows you to provide a map of column spans for different screen sizes. This is based on tailwind breakpoints.
// This is for the grid/form that contains your layout. For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
// Example: ColumnSpan(map[string]int{"xs": 2, "sm": 4, "md": 6 "lg": 8, "xl": 10})
func (rg *RepeaterResolvable[T]) ColumnSpan(spans map[string]int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFn is a callback wrapper for ColumnSpan
func (rg *RepeaterResolvable[T]) ColumnSpanFn(spans func(ctx *ctxForm.Field[T]) map[string]int) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, spans)
	return rg
}

// ColumnSpanFull allows you to set a full column span for your layout. This is for the grid/form that contains your layout.
// For controlling the column span of the fields inside your layout, use the SchemaColumns methods.
func (rg *RepeaterResolvable[T]) ColumnSpanFull() *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.ColumnSpanMap, map[string]int{})
	return rg
}

// Attributes allows you to provide custom attributes applied inline to your layout's <div/> element.'
func (rg *RepeaterResolvable[T]) Attributes(attributes map[string]any) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// AttributesFn is a callback wrapper for Attributes
func (rg *RepeaterResolvable[T]) AttributesFn(attributes func(ctx *ctxForm.Field[T]) map[string]any) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.AttributesMap, attributes)
	return rg
}

// Hidden hides the field from the form. When enabled, no content will be rendered for this field.
func (ir *RepeaterResolvable[T]) Hidden() *RepeaterResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, true)
	return ir
}

// HiddenFn is a callback wrapper for Hidden
func (ir *RepeaterResolvable[T]) HiddenFn(value func(ctx *ctxForm.Field[T]) bool) *RepeaterResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, value)
	return ir
}

// Visible makes the layout visible. By default, all layouts are visible. See Hidden for the inverse.
func (ir *RepeaterResolvable[T]) Visible(con ...bool) *RepeaterResolvable[T] {
	if len(con) > 0 {
		tools.SetFieldValue(&ir.HiddenBool, !con[0])
		return ir
	}
	tools.SetFieldValue(&ir.HiddenBool, false)
	return ir
}

// VisibleFn is a callback wrapper for Visible
func (ir *RepeaterResolvable[T]) VisibleFn(value func(ctx *ctxForm.Field[T]) bool) *RepeaterResolvable[T] {
	tools.SetFieldValue(&ir.HiddenBool, func(ctx *ctxForm.Field[T]) bool {
		return !value(ctx)
	})
	return ir
}

// Disabled disables this layout. When a layout is disabled, every form
// component nested underneath it is disabled too (they can not be interacted
// with and are not submitted with the form).
func (ir *RepeaterResolvable[T]) Disabled() *RepeaterResolvable[T] {
	tools.SetFieldValue(&ir.DisabledBool, true)
	return ir
}

// DisabledFn is a callback wrapper for Disabled, resolving the disabled state
// per request. When it resolves true, all descendant components are disabled.
func (ir *RepeaterResolvable[T]) DisabledFn(value func(ctx *ctxForm.Field[T]) bool) *RepeaterResolvable[T] {
	tools.SetFieldValue(&ir.DisabledBool, value)
	return ir
}

// END GENERATED METHODS
