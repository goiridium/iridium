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
	"github.com/iridiumgo/iridium/core/tools"
)

// Repeater renders a repeating set of "card" sub-forms that round-trip into a Go slice on the model
// (e.g. Nested []NestedItem).  The user defines the inner schema once and the
// server stamps it out N times based on the count in the submitted form data
// or the length of the slice when filling.
//
// Field naming:
//   - Each generated field's HTML form name (FormPathNameStr) ends with a
//     gorilla/form-compatible terminal like "Nested[0].Whatever" so that
//     ParseFormToGorilla → FormValuesToType decodes back into a slice.
//   - The Iridium-internal tree path stays "::"-delimited
//     (e.g. "Nested::[0]::Nested[0].Whatever") so per-field navigation, the
//     FlatForm map, and live-cycle hooks keep working.
//
// Add / delete / reorder are server-driven: the front-end fires an
// `iridium:repeater-update` event that re-runs the live form lifecycle, the
// repeater's Schema callback normalizes the submitted data (compacts gaps from
// deletions, applies Order[] from drag-and-drop), and the form re-renders.

type RepeaterResolvable[T core.Model] struct {
	*field.BaseFormFieldLayoutResolvable[T]
	ReorderableBool   tools.Resolvable[*ctxForm.Field[T], bool]
	DeleteableBool    tools.Resolvable[*ctxForm.Field[T], bool]
	DuplicateableBool tools.Resolvable[*ctxForm.Field[T], bool]
	CollapsableBool   tools.Resolvable[*ctxForm.Field[T], bool]
	MaxCardCount      tools.Resolvable[*ctxForm.FormSubmit[T], int]
	MinCardCount      tools.Resolvable[*ctxForm.FormSubmit[T], int]
	originalFieldsArr []field.IFormFieldResolvable[T]
}

func NewRepeaterResolvable[T core.Model](name string) *RepeaterResolvable[T] {
	rr := &RepeaterResolvable[T]{
		BaseFormFieldLayoutResolvable: field.NewBaseFormFieldLayoutResolvable[T](name),
		MaxCardCount:                  tools.Resolvable[*ctxForm.FormSubmit[T], int]{StaticValue: 100, IsStatic: true},
		MinCardCount:                  tools.Resolvable[*ctxForm.FormSubmit[T], int]{StaticValue: 0, IsStatic: true},
	}

	// Repeaters are always live — the front-end fires repeater-update events
	// that drive add / delete / reorder through the live cycle.
	tools.SetFieldValue(&rr.LiveBool, true)

	return rr
}

// Reorderable shows a drag handle on each card and lets the user reorder
// them.  The new order is submitted as a hidden Order[] array which the
// repeater applies in normalizeRepeaterData before the form re-renders.
func (rg *RepeaterResolvable[T]) Reorderable() *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.ReorderableBool, true)
	return rg
}

// ReorderableFn is the per-request variant — useful when reorder should
// only be available to certain users or in certain modes.
func (rg *RepeaterResolvable[T]) ReorderableFn(reorderable func(ctx *ctxForm.Field[T]) bool) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.ReorderableBool, reorderable)
	return rg
}

// Deleteable shows a delete button on each card.  Deleting fires an
// iridium:repeater-update event; normalizeRepeaterData compacts the gap
// from the deleted index, and the form re-renders with N-1 cards.  Pair
// with MinCount to keep at least one card on screen.
func (rg *RepeaterResolvable[T]) Deleteable() *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.DeleteableBool, true)
	return rg
}

// DeleteableFn is the per-request variant of Deleteable.
func (rg *RepeaterResolvable[T]) DeleteableFn(deleteable func(ctx *ctxForm.Field[T]) bool) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.DeleteableBool, deleteable)
	return rg
}

// MaxCount caps the number of cards.  Once reached, the Add button is
// hidden client-side AND the server clamps card count in
// normalizeRepeaterData (defence-in-depth — a hand-crafted POST with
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

// Collapsable adds a chevron toggle on each card so users can fold
// individual cards down to a header summary.  Collapsed state is purely
// client-side — it doesn't survive a re-render of the form.
func (rg *RepeaterResolvable[T]) Collapsable() *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.CollapsableBool, true)
	return rg
}

// CollapsableFn is the per-request variant of Collapsable.
func (rg *RepeaterResolvable[T]) CollapsableFn(collapsable func(ctx *ctxForm.Field[T]) bool) *RepeaterResolvable[T] {
	tools.SetFieldValue(&rg.CollapsableBool, collapsable)
	return rg
}

func (rr *RepeaterResolvable[T]) Copy() field.IFormFieldResolvable[T] {
	return &RepeaterResolvable[T]{
		BaseFormFieldLayoutResolvable: rr.BaseFormFieldLayoutResolvable.Copy(),
		ReorderableBool:               rr.ReorderableBool,
		DeleteableBool:                rr.DeleteableBool,
		DuplicateableBool:             rr.DuplicateableBool,
		CollapsableBool:               rr.CollapsableBool,
		MaxCardCount:                  rr.MaxCardCount,
		MinCardCount:                  rr.MinCardCount,
		originalFieldsArr:             rr.originalFieldsArr,
	}
}

func (rg *RepeaterResolvable[T]) Resolve(ctx *ctxForm.Field[T]) field.IField {
	return bootstrap.MustResolveConcreteWithContext[*RepeaterResolvable[T], *RepeaterConcrete, *ctxForm.Field[T]](
		ctx, resolvers.RepeaterResolver, rg,
	)
}

// Schema defines the per-card sub-form.  The fields you pass here are deep-
// copied for each card on every form resolution, with their HTML names
// rewritten so they round-trip into a slice on the model.
//
// For v1, schema entries are expected to be terminal field components (Input,
// Select, Switch, Time, Range, etc.).  Nested layouts inside a card are not
// guaranteed to round-trip correctly because the gorilla decoder uses dotted
// paths and array indices, not Iridium's "::" delimiter — adding nested
// layouts is a v2 task.
func (rg *RepeaterResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *RepeaterResolvable[T] {
	// Runtime check to ensure no layouts are provided, as per comment above
	for _, f := range fields {
		if _, ok := f.(field.IFormFieldLayoutResolvable[T]); ok {
			panic(fmt.Sprintf("Repeaters cannot contain nested layouts — field '%s' is a layout. This is a future feature that is not quite ready....", f.GetName()))
		}
	}

	rg.originalFieldsArr = fields

	// Eagerly wire actionable carriers so live actions on inner fields are
	// reachable even before any card is generated.  Without this the form's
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
// deep-copying the user-defined schema and rewriting each field's path so the
// terminal segment is "RepeaterName[i].FieldName" — which is what gorilla/form
// expects when decoding into a slice.
func (rg *RepeaterResolvable[T]) buildCardForIndex(i int) *RepeaterCardResolvable[T] {
	repeaterName := rg.GetName()
	repeaterPath := rg.GetFormPathNameStr()
	cardName := fmt.Sprintf("[%d]", i)
	cardPath := repeaterPath + formConfig.NestedDelimiter + cardName

	// Copy and rename each user-defined field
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
		// Override the form path so the LAST "::" segment is gorilla-decodable
		gorillaTerminal := fmt.Sprintf("%s[%d].%s", repeaterName, i, newField.GetName())
		newField.ISetFormPathName(cardPath + formConfig.NestedDelimiter + gorillaTerminal)
		newFields = append(newFields, newField)
	}

	rcr := NewRepeaterCardResolvable[T](cardName)
	rcr.SchemaColumnsArr = rg.SchemaColumnsArr
	rcr.Index = i
	rcr.RepeaterNameStr = repeaterName
	rcr.ReorderableBool = rg.ReorderableBool
	rcr.DeleteableBool = rg.DeleteableBool
	rcr.DuplicateableBool = rg.DuplicateableBool
	rcr.CollapsableBool = rg.CollapsableBool
	rcr.DisabledBool = rg.DisabledBool
	rcr.Schema(newFields...)
	rcr.ISetParentLayout(rg.BaseFormFieldLayoutResolvable)
	return rcr
}

// normalizeRepeaterData rewrites url.Values in place so that all keys
// belonging to this repeater have contiguous, zero-based indices.  It also
// applies any Order[] permutation supplied by the front-end (drag reorder).
//
// Returns the final card count, clamped to [min, max].
//
// We have to handle TWO key shapes because data flows through this function
// at different lifecycle points:
//   - Fill (edit): keys are gorilla-form encoded — "Nested[0].Whatever"
//   - Submit (action / live): keys are full Iridium paths —
//     "Nested::[0]::Nested[0].Whatever"
//
// Both contain the index inside the FIRST set of brackets after the
// repeater's name (with or without an intervening "::").  We extract the
// index from there and, when rewriting, substitute every occurrence of
// "[oldIdx]" with "[newIdx]" in the key — that handles both the card-path
// segment and the inner gorilla terminal at the same time.
//
// Edge cases:
//   - If neither _Count nor data keys are present, count starts at 0 and is
//     bumped to MinCount when needed (so empty edits show MinCount cards).
//   - When the front-end requests MORE cards than there is data for (e.g.
//     the "add" button just bumped _Count), the trailing slots emit as
//     fresh empty cards.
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
	//    OLD index.  ownsKey returns false for unrelated form fields.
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
	//    new card has no data keys yet).  Otherwise infer from data.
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

	// 6. Build a remap (oldIdx -> newIdx) and rewrite all matching keys to
	//    the canonical Iridium full-path form. Submitted form data already
	//    arrives in this shape, but a fresh fill produces gorilla-only keys
	//    (e.g. "Nested[0].Whatever") because that's what gorilla/form's
	//    encoder spits out — and field lookup at resolve time happens by
	//    FormPathNameStr, which is the FULL path. Always normalizing to the
	//    full form means the field-resolver finds its value whether we got
	//    here from Fill or Submit.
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
			// Old index that didn't survive the permutation — was deleted.
			continue
		}
		canonical, ok := canonicalRepeaterKey(k, name, idx, newIdx)
		if !ok {
			// Defensive: shouldn't happen for keys that extractRepeaterIndex
			// already accepted, but if it does we'd rather keep the value
			// (with a swapped index) than silently drop it.
			rewritten[swapBracketIndex(k, idx, newIdx)] = v
			continue
		}
		rewritten[canonical] = v
	}

	// 7. Replace the original data in place.  We can't reassign the map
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

// extractRepeaterIndex pulls the card index out of a repeater field's key.
// The invariant across every shape we ever produce is that the gorilla
// terminal "<name>[<n>]." appears somewhere in the key — at the very start
// for top-level fill (Foo[3].x), and embedded deeper for live/submit
// (Foo::[3]::Foo[3].x) or for repeaters nested inside layouts
// (Options::CallLetterCo::CallLetters::[0]::CallLetters[0].CallLetter).
//
// We scan for that substring rather than insisting on a prefix match,
// because layout containers (FormTabs / FormFieldSet / etc.) prepend
// their own "::"-delimited names onto child paths and the repeater's
// name no longer sits at position 0.
func extractRepeaterIndex(key, name string) (int, bool) {
	needle := name + "["
	search := key
	offset := 0
	for {
		pos := strings.Index(search, needle)
		if pos < 0 {
			return 0, false
		}
		// Ensure the match is at the start of a "segment" — either at the
		// very beginning of the key, or right after a "::" delimiter.  Without
		// this guard a field literally named "MyCallLetters" would be matched
		// when we asked about "CallLetters", which is a footgun for users
		// whose schemas happen to share suffixes.
		absPos := offset + pos
		if absPos > 0 {
			before := key[:absPos]
			if !strings.HasSuffix(before, formConfig.NestedDelimiter) {
				// Move on past this false positive.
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
			// Numeric parse failed — advance past this occurrence.
			search = key[absPos+1:]
			offset = absPos + 1
			continue
		}
		// Confirm this is the gorilla terminal (followed by ".") or the
		// card-path marker followed by "::".  Anything else means it's some
		// other field that happens to embed the name.
		tail := rest[end+1:]
		if strings.HasPrefix(tail, ".") || strings.HasPrefix(tail, formConfig.NestedDelimiter) || tail == "" {
			return n, true
		}
		search = key[absPos+1:]
		offset = absPos + 1
	}
}

// isRepeaterKey returns true if the given form-data key is one we own — i.e.
// we should clear it out before writing the rewritten map back.
func isRepeaterKey(key, name string) bool {
	_, ok := extractRepeaterIndex(key, name)
	return ok
}

// swapBracketIndex replaces every occurrence of "[<old>]" in key with
// "[<new>]".  Inside the same key both the card-path index and the inner
// gorilla terminal index are the same N, so a single global replace handles
// both.
func swapBracketIndex(key string, oldIdx, newIdx int) string {
	from := "[" + strconv.Itoa(oldIdx) + "]"
	to := "[" + strconv.Itoa(newIdx) + "]"
	return strings.ReplaceAll(key, from, to)
}

// canonicalRepeaterKey returns the FULL Iridium path form for a repeater key
// at the new index.  The shape is:
//
//	<prefix><name>::[<newIdx>]::<name>[<newIdx>].<inner>
//
// Where <prefix> is whatever layout path the repeater itself sits under
// (empty for top-level repeaters, "Options::CallLetterCo::" for one nested
// in tabs, etc.) and <inner> is everything after the gorilla terminal
// "<name>[<oldIdx>]." in the source key.  Works for all source shapes:
//
//	Nested[0].Whatever                                      -> Nested::[1]::Nested[1].Whatever
//	Nested::[0]::Nested[0].Whatever                         -> Nested::[1]::Nested[1].Whatever
//	Options::Tab::CallLetters[0].CallLetter                 -> Options::Tab::CallLetters::[1]::CallLetters[1].CallLetter
//	Options::Tab::CallLetters::[0]::CallLetters[0].CallLetter
//	                                                        -> Options::Tab::CallLetters::[1]::CallLetters[1].CallLetter
//
// Returns (key, false) when the gorilla terminal can't be located, which
// means the key wasn't actually one of ours and the caller should fall back
// to the simpler swapBracketIndex.
func canonicalRepeaterKey(key, name string, oldIdx, newIdx int) (string, bool) {
	gorillaTerminal := fmt.Sprintf("%s[%d].", name, oldIdx)
	pos := strings.Index(key, gorillaTerminal)
	if pos < 0 {
		return key, false
	}
	inner := key[pos+len(gorillaTerminal):]

	// Whatever sits before the gorilla terminal in the source key is the
	// layout prefix this repeater lives under — strip any existing card
	// marker ("<name>::[<old>]::") that was already there so we don't
	// double it after we re-emit the canonical form.
	prefix := key[:pos]
	cardMarker := fmt.Sprintf("%s%s[%d]%s", name, formConfig.NestedDelimiter, oldIdx, formConfig.NestedDelimiter)
	if idx := strings.Index(prefix, cardMarker); idx >= 0 {
		prefix = prefix[:idx]
	} else {
		// No card marker — but the prefix might still end in the bare
		// repeater name from a "<prefix>::<name>" reference (e.g. fill
		// keys constructed from a layout-path tree).  Trim a trailing
		// "<name>::" so we don't double-name it in the rewrite.
		trail := name + formConfig.NestedDelimiter
		if strings.HasSuffix(prefix, trail) {
			prefix = prefix[:len(prefix)-len(trail)]
		}
	}

	return fmt.Sprintf(
		"%s%s%s[%d]%s%s[%d].%s",
		prefix,
		name, formConfig.NestedDelimiter, newIdx,
		formConfig.NestedDelimiter, name, newIdx,
		inner,
	), true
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
func (rg *RepeaterResolvable[T]) SchemaColumnsFixedFn(spans func(ctx *ctxForm.Field[T]) int) {
	tools.SetFieldValue(&rg.BaseFormFieldLayoutResolvable.SchemaColumnsArr, func(ctx *ctxForm.Field[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(spans(ctx))
	})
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
func (rg *RepeaterResolvable[T]) ColumnsFixedFn(spans func(ctx *ctxForm.Field[T]) int) {
	tools.SetFieldValue(&rg.ColumnSpanMap, func(ctx *ctxForm.Field[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(spans(ctx))
	})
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

// END GENERATED METHODS
