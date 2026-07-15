package components

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/auth/gate"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/field"
	fieldComponents "github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/rules"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/request"
)

const maxInlineSelectBodyBytes = 64 << 10

// SelectColumnResolvable renders an existing form select inside a table cell.
// Its embedded field owns options, mutations, and validation rules.
type SelectColumnResolvable[T core.Model, SearchQuery any, SortQuery any] struct {
	column.ColumnResolvable[T, SearchQuery, SortQuery]
	SelectField *fieldComponents.SelectResolvable[T, string]
	AuthorizeFn func(ctx *ctxTable.InlineEdit[T]) bool
	UpdateFn    func(state string, ctx *ctxTable.InlineEdit[T]) error
}

func NewSelectColumnResolvable[T core.Model, SearchQuery any, SortQuery any](name string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	RegisterSelectColumnResolvers[T, SearchQuery, SortQuery]()
	return &SelectColumnResolvable[T, SearchQuery, SortQuery]{
		ColumnResolvable: *column.NewResolvableColumn[T, SearchQuery, SortQuery](name),
		SelectField:      fieldComponents.NewSelectResolvable[T, string](name),
		AuthorizeFn: func(ctx *ctxTable.InlineEdit[T]) bool {
			return gate.Can(ctx, "update", ctx.Model)
		},
	}
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) Resolve(ctx *ctxDriver.Column) column.IColumnConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*SelectColumnResolvable[T, SearchQuery, SortQuery], *SelectColumnConcrete[T, SearchQuery, SortQuery], *ctxDriver.Column](
		ctx, resolvers.SelectColumnResolver, s,
	)
}

// Field replaces the column's internal select with a copy of an existing form
// select configuration. This lets applications share options, rules, and field
// callbacks without sharing mutable resolver state between a form and table.
func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) Field(selectField *fieldComponents.SelectResolvable[T, string]) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	if selectField != nil {
		s.SelectField = selectField.Copy().(*fieldComponents.SelectResolvable[T, string])
	}
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) Options(options []collections.Pair[string, string]) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.Options(options)
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) OptionsFn(fn func(ctx *ctxForm.Field[T]) []collections.Pair[string, string]) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.OptionsFn(fn)
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) OptionsUnordered(options map[string]string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.OptionsUnordered(options)
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) Placeholder(value string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.Placeholder(value)
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) Nullable() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.Nullable()
	return s
}

// SelectSearchable enables client-side searching inside the select. The
// column's Searchable method controls table-wide searching.
func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) SelectSearchable() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.Searchable()
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) Scrollable() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.Scrollable()
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) Disabled() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.Disabled()
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) DisabledFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.DisabledFn(fn)
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) ReadOnly() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.ReadOnly()
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) ReadOnlyFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.ReadOnlyFn(fn)
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) Hidden() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.Hidden()
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) HiddenFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.HiddenFn(fn)
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) MutateStateBeforeValidate(fn func(state string, ctx *ctxForm.Field[T]) (string, error)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.MutateStateBeforeValidate(fn)
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) AfterStateUpdated(fn func(state string, ctx *ctxForm.Field[T]) (string, error)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.SelectField.AfterStateUpdated(fn)
	return s
}

// AuthorizeUsing controls both whether a cell is editable and whether its POST
// is accepted. The default checks the model's "update" gate or policy.
func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) AuthorizeUsing(fn func(ctx *ctxTable.InlineEdit[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.AuthorizeFn = fn
	return s
}

// UpdateUsing persists a validated scalar selection. It is intentionally
// explicit so custom stores can perform an atomic field update when required.
func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) UpdateUsing(fn func(state string, ctx *ctxTable.InlineEdit[T]) error) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	s.UpdateFn = fn
	return s
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) HandleInlineUpdate(w http.ResponseWriter, r *http.Request, modelDriver driver.IDriver[T]) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	r.Body = http.MaxBytesReader(w, r.Body, maxInlineSelectBodyBytes)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid inline field value", http.StatusBadRequest)
		return
	}

	model, err := modelDriver.FindByID(r.PathValue("id"))
	if err != nil || model == nil {
		http.NotFound(w, r)
		return
	}
	state := r.PostForm[s.GetKey()]
	if len(state) == 0 {
		state = []string{""}
	}

	tableRequest := inlineEditTableRequest(r)
	inlineCtx := newInlineEditContext(r, w, model, modelDriver, s.GetKey(), state, tableRequest)
	if s.AuthorizeFn == nil || !s.AuthorizeFn(inlineCtx) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if s.UpdateFn == nil {
		http.Error(w, "Inline select update callback is not configured", http.StatusInternalServerError)
		return
	}

	fieldCtx := newInlineSelectFieldContext(r, w, model, modelDriver, s.GetKey(), state, true)
	if s.SelectField.HiddenBool.Get(fieldCtx) || s.SelectField.DisabledBool.Get(fieldCtx) || s.SelectField.ReadOnlyBool.Get(fieldCtx) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	mutated, err := s.SelectField.GetMutateStateBeforeValidate()(state, fieldCtx)
	if err != nil {
		http.Error(w, "Unable to validate inline field", http.StatusUnprocessableEntity)
		return
	}
	fieldCtx.Data.Set(s.GetKey(), "")
	fieldCtx.Data[s.GetKey()] = mutated
	concrete := s.resolveField(fieldCtx, model, mutated, r.PathValue("id"), r.URL.Query().Get("feid"), r.URL.Path, true, tableRequest)
	if concrete.HasFailedValidation() {
		_ = concrete.Component().Render(r.Context(), w)
		return
	}

	updated, err := s.SelectField.GetAfterStateUpdated()(mutated, fieldCtx)
	if err != nil {
		http.Error(w, "Unable to update inline field", http.StatusUnprocessableEntity)
		return
	}
	if len(updated) == 0 {
		updated = []string{""}
	}
	fieldCtx.Data[s.GetKey()] = updated
	concrete = s.resolveField(fieldCtx, model, updated, r.PathValue("id"), r.URL.Query().Get("feid"), r.URL.Path, true, tableRequest)
	if concrete.HasFailedValidation() {
		_ = concrete.Component().Render(r.Context(), w)
		return
	}
	inlineCtx.State = updated
	if err := s.UpdateFn(updated[0], inlineCtx); err != nil {
		http.Error(w, "Unable to save inline field", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	finalCtx := newInlineSelectFieldContext(r, w, model, modelDriver, s.GetKey(), updated, false)
	_ = s.resolveField(finalCtx, model, updated, r.PathValue("id"), r.URL.Query().Get("feid"), r.URL.Path, true, tableRequest).Component().Render(r.Context(), w)
}

func (s *SelectColumnResolvable[T, SearchQuery, SortQuery]) resolveField(ctx *ctxForm.Field[T], model *T, state []string, rowID string, tableFEID string, updateRoute string, editable bool, tableRequest request.TableRequest) *fieldComponents.SelectConcrete {
	copyField := s.SelectField.Copy().(*fieldComponents.SelectResolvable[T, string])
	copyField.HiddenBool = s.SelectField.HiddenBool
	copyField.IDStr = fieldUtil.SanitizeNameToID(strings.Join([]string{tableFEID, s.GetKey(), rowID}, "-"))
	tools.SetFieldValue(&copyField.LabelStr, "")
	tools.SetFieldValue(&copyField.DescriptionStr, "")
	tools.SetFieldValue(&copyField.TooltipStr, "")

	inlineCtx := newInlineEditContext(ctx.Request, ctx.Writer, model, ctx.Driver, s.GetKey(), state, tableRequest)
	canEdit := editable && updateRoute != "" && s.UpdateFn != nil && s.AuthorizeFn != nil && s.AuthorizeFn(inlineCtx)
	if !canEdit {
		copyField.Disabled()
	} else {
		route := strings.ReplaceAll(updateRoute, "{column}", url.PathEscape(s.GetKey()))
		route = strings.ReplaceAll(route, "{id}", url.PathEscape(rowID))
		if tableFEID != "" {
			route += "?feid=" + url.QueryEscape(tableFEID)
		}
		attrs := templ.Attributes{
			"hx-post":         route,
			"hx-trigger":      "change",
			"hx-target":       "closest td",
			"hx-swap":         "innerHTML",
			"hx-disabled-elt": "closest .ir-select",
		}
		merged := templ.Attributes(tools.MergeMaps(copyField.AttributesMap.Get(ctx), attrs))
		tools.SetFieldValue(&copyField.AttributesMap, merged)
	}
	ctx.Data[s.GetKey()] = state
	concrete := copyField.Resolve(ctx).(*fieldComponents.SelectConcrete)
	// Inline selects accept fresh server attributes during table morphs so
	// per-row authorization changes are reflected by the trigger immediately.
	concrete.MorphBool = true
	// The table header already labels the field. Keep the required rule active,
	// but do not render a second label and asterisk inside every cell.
	concrete.RequiredBool = false
	return concrete
}

func newInlineEditContext[T core.Model](r *http.Request, w http.ResponseWriter, model *T, modelDriver driver.IDriver[T], key string, state []string, tableRequest request.TableRequest) *ctxTable.InlineEdit[T] {
	return &ctxTable.InlineEdit[T]{
		Context:      context.NewContext(r, w),
		Model:        model,
		Driver:       modelDriver,
		ColumnKey:    key,
		State:        state,
		TableRequest: tableRequest,
	}
}

// inlineEditTableRequest resolves state for standalone inline POSTs, which do
// not carry the table's already-resolved column context.
func inlineEditTableRequest(r *http.Request) request.TableRequest {
	feID := r.URL.Query().Get("feid")
	currentURL := r.Header.Get("HX-Current-URL")
	if currentURL == "" {
		return request.NewTableRequestForTable(r, feID)
	}
	parsed, err := url.Parse(currentURL)
	if err != nil {
		return request.NewTableRequestForTable(r, feID)
	}
	currentRequest := r.Clone(r.Context())
	currentRequest.URL = parsed
	return request.NewTableRequestForTable(currentRequest, feID)
}

func newInlineSelectFieldContext[T core.Model](r *http.Request, w http.ResponseWriter, model *T, modelDriver driver.IDriver[T], key string, state []string, validate bool) *ctxForm.Field[T] {
	data := url.Values{key: append([]string(nil), state...)}
	ctx := &ctxForm.Field[T]{
		FormSubmit: ctxForm.FormSubmit[T]{
			Context:   context.NewContext(r, w),
			Model:     model,
			Operation: enum.FormOperationEdit.String(),
			TargetID:  core.GetID(model),
			Driver:    modelDriver,
			Data:      data,
		},
		WillValidateBool: validate,
	}
	ctx.GetFn = func(path string, _ bool) (string, error) {
		return data.Get(path), nil
	}
	ctx.GetArrFn = func(path string, _ bool) ([]string, error) {
		return data[path], nil
	}
	ctx.SetFn = func(path, value string) error {
		data.Set(path, value)
		return nil
	}
	ctx.SetArrFn = func(path string, value []string) error {
		data[path] = value
		return nil
	}
	var failures []string
	ctx.FailFn = func(message string) { failures = append(failures, message) }
	ctx.PendingFailuresFn = func() []string { return failures }
	return ctx
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run tools/generate_builders/main.go
// To regenerate: go generate ./...

// State will apply the following string value to all cells in this column. For dynamic values, use StateFn.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) State(value string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tcr.StateCallbackFn = func(val string, ctx *ctxDriver.TableCell[T]) string {
		return value
	}
	return tcr
}

// StateFn allows you to modify the original state of this column's cell's value.
// For example, you can use this to apply a dynamic value based on the current request, or the current model instance for this row.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) StateFn(fn func(value string, ctx *ctxDriver.TableCell[T]) string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tcr.StateCallbackFn = fn
	return tcr
}

// ComponentAttributes allows you to specify the attributes directly on this column's component. This contrasts CellAttributes which allows you to set attributes directly
// on the cell's <td> tag. For example, for a BadgeColumn, you can use ComponentAttributes to directly set a style attribute to change its colour.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) ComponentAttributes(attrs templ.Attributes) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.ComponentAttributeMap, attrs)
	return tcr
}

// ComponentAttributesFn is a callback alias for ComponentAttributes
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) ComponentAttributesFn(fn func(ctx *ctxDriver.TableCell[T]) templ.Attributes) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.ComponentAttributeMap, fn)
	return tcr
}

// CellAttributes will apply the following attributes to all cells in this column.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) CellAttributes(attrs templ.Attributes) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.CellAttributesMap, attrs)
	return tcr
}

// CellAttributesFn allows you to modify the original attributes of this column's cell. This can be done on a cell-by-cell basis for this column.
// For example, you can use this to apply a dynamic class based on the current request, or the current model instance for this row.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) CellAttributesFn(fn func(ctx *ctxDriver.TableCell[T]) templ.Attributes) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.CellAttributesMap, fn)
	return tcr
}

// CellTooltip sets explanatory text shown when a cell in this column is hovered or focused.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) CellTooltip(tooltip string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.CellTooltipStr, tooltip)
	return tcr
}

// CellTooltipFn resolves explanatory text for each cell in this column.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) CellTooltipFn(fn func(ctx *ctxDriver.TableCell[T]) string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.CellTooltipStr, fn)
	return tcr
}

// ClickToCopy makes the cell copy its displayed value to the clipboard when clicked.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) ClickToCopy(enabled ...bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	on := true
	if len(enabled) > 0 {
		on = enabled[0]
	}
	tcr.ClickToCopyBool = on
	return tcr
}

// Label allows you to provide a label for this column.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) Label(label string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.LabelStr, label)
	return tcr
}

// LabelFn is a callback wrapper for Label
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) LabelFn(fn func(ctx *ctxDriver.Column) string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.LabelStr, fn)
	return tcr
}

// Tooltip sets explanatory text shown when the column header is hovered or focused.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) Tooltip(tooltip string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.TooltipStr, tooltip)
	return tcr
}

// TooltipFn resolves the column header tooltip per request.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) TooltipFn(fn func(ctx *ctxDriver.Column) string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.TooltipStr, fn)
	return tcr
}

// Toggleable allows users to toggle the visiblity (client side) of this column on and off
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) Toggleable() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tcr.ToggleableBool = true
	return tcr
}

// HiddenByDefault sets the Toggleable state of this column to false by default (it also ensure this field is toggleable)
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) HiddenByDefault() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tcr.ToggleableBool = true
	tcr.HiddenByDefaultBool = true
	return tcr
}

// Resizable lets the user drag this column's right edge to change its width.
// Widths are applied client-side and persisted in the URL so they survive a reload.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) Resizable() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tcr.ResizableBool = true
	return tcr
}

// MaxTextWidth limits the column's displayed width in pixels and truncates overflowing content.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) MaxTextWidth(width int) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	if width < 0 {
		width = 0
	}
	tcr.MaxTextWidthPxInt = width
	return tcr
}

// Exclude permanently hides this column server-side. It will never be sent to the frontend.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) Exclude() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.HiddenBool, true)
	return tcr
}

// ExcludeFn hides this column server-side when the provided callback returns true.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) ExcludeFn(fn func(ctx *ctxDriver.Column) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.HiddenBool, fn)
	return tcr
}

// Sortable allows you to make this column sortable. Iridium's drivers provide default sorting for most columns. See any of the
// GormSortable, ArraySortable, or ApiSortable methods for more information on defining how your sort query is performed.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) Sortable() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.SortableBool, true)
	return tcr
}

// SortableFn is a callback wrapper for Sortable. You can dynamically make this column sortable based on the current request, or the current model instance for this row for example.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) SortableFn(fn func(ctx *ctxDriver.Column) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.SortableBool, fn)
	return tcr
}

// Searchable allows you to make this column searchable. Iridium's drivers provide default searching for most columns. See any of the
// GormSearchable, ArraySearchable, or ApiSearchable methods for more information on defining how your search query is performed.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) Searchable() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.SearchableBool, true)
	return tcr
}

// SearchableFn is a callback wrapper for Searchable. You can dynamically make this column searchable based on the current request, or the current model instance for this row for example.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) SearchableFn(fn func(ctx *ctxDriver.Column) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&tcr.SearchableBool, fn)
	return tcr
}

// GormSortQuery injects the current gorm query into a callback method so you can define how your sort query is performed.
// Please note: This only runs when using the Gorm driver is in use for this table.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) SortQueryUsing(fn SortQuery) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tcr.SortQueryFn = fn
	tcr.UsingCustomSortQueryBool = true
	return tcr
}

// GormSearchQuery injects the current gorm query into a callback method so you can define how your search query is performed.
// Please note: This only runs when using the Gorm driver is in use for this table.
func (tcr *SelectColumnResolvable[T, SearchQuery, SortQuery]) SearchQueryUsing(fn SearchQuery) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tcr.SearchQueryFn = fn
	tcr.UsingCustomSearchQueryBool = true
	return tcr
}

// ExactLength fails if any non-empty value is not exactly length runes.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ExactLength(length int) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ExactLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// In fails if any non-empty value is not in the allowed set.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) In(allowed ...string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) InFn(fn func(ctx *ctxForm.Field[T]) (allowed []string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// Is fails if the submitted values differ from expected — useful for asserting a readonly field was not tampered with.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) Is(expected []string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Is(expected))
	return ir
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) IsFn(fn func(ctx *ctxForm.Field[T]) (expected []string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) LengthBetween(min, max int) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) LengthBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}

// MaxLength fails if any non-empty value exceeds length runes.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) MaxLength(length int) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.MaxLength(length))
	return ir
}

// MaxLengthFn is the dynamic variant of MaxLength; resolves the limit per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) MaxLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.MaxLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// MinLength fails if any non-empty value is shorter than length runes.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) MinLength(length int) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.MinLength(length))
	return ir
}

// MinLengthFn is the dynamic variant of MinLength; resolves the minimum per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) MinLengthFn(fn func(ctx *ctxForm.Field[T]) (length int, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.MinLengthFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// NoImplicitRules disables any automatically-applied validation rules for this field.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) NoImplicitRules() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ImplicitRulesBool = false
	return ir
}

// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) NotIn(disallowed ...string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) NotInFn(fn func(ctx *ctxForm.Field[T]) (disallowed []string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// Prohibited fails if any non-empty value is submitted for this field.
func (r *SelectColumnResolvable[T, SearchQuery, SortQuery]) Prohibited() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *SelectColumnResolvable[T, SearchQuery, SortQuery]) ProhibitedFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Prohibited()))
	return r
}

// Prohibits fails if this field has a value and the named other field also has a value.
func (r *SelectColumnResolvable[T, SearchQuery, SortQuery]) Prohibits(other string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *SelectColumnResolvable[T, SearchQuery, SortQuery]) ProhibitsFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return r
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label.
func (r *SelectColumnResolvable[T, SearchQuery, SortQuery]) Required() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&r.SelectField.RequiredBool, true)
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Required())
	return r
}

// RequiredFn conditionally marks the field required based on the callback's return value.
// Drives both the asterisk indicator and the validation rule per request.
func (r *SelectColumnResolvable[T, SearchQuery, SortQuery]) RequiredFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	tools.SetFieldValue(&r.SelectField.RequiredBool, fn)
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Required()))
	return r
}

// Rules sets a list of validation rules to run against this field's value.
func (r *SelectColumnResolvable[T, SearchQuery, SortQuery]) Rules(fns ...*rules.Rule) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	r.SelectField.ValidationRulesArr = fns
	return r
}

// RulesFn computes this field's full rule set per request — the dynamic counterpart of Rules(...).
func (r *SelectColumnResolvable[T, SearchQuery, SortQuery]) RulesFn(fn func(ctx *ctxForm.Field[T]) []*rules.Rule) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule](fn)))
	return r
}

// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) Same(other string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) SameFn(fn func(ctx *ctxForm.Field[T]) (other string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

// Single fails if more than one value is provided.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) Single() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Single())
	return ir
}

// SingleFn runs Single only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) SingleFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Single()))
	return ir
}

// ValidateFn adds a custom validator to this field.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ValidateFn(fn rules.CustomValidationCallback[T]) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.CustomValidationRulesArr = append(ir.SelectField.CustomValidationRulesArr, rules.Custom[T](fn))
	return ir
}

// ArrayContains fails if the value slice does not contain needle at least once.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayContains(needle string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}

// ArrayContainsFn is the dynamic variant of ArrayContains; resolves the needle per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayContainsFn(fn func(ctx *ctxForm.Field[T]) (needle string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayContainsFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

// ArrayCount fails if the number of items in the slice is not exactly count.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayCount(count int) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayCount(count))
	return ir
}

// ArrayCountFn is the dynamic variant of ArrayCount; resolves the required count per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayCountFn(fn func(ctx *ctxForm.Field[T]) (count int, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// ArrayCountBetween fails if the number of non-empty items is outside [min, max].
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayCountBetween(min, max int) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

// ArrayCountBetweenFn is the dynamic variant of ArrayCountBetween; resolves min and max per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayCountBetweenFn(fn func(ctx *ctxForm.Field[T]) (min, max int, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayCountBetweenFn(field.AdaptRuleArgs3[T, int, int, bool](fn)))
	return ir
}

// ArrayDistinct fails if any two non-empty items in the slice are equal after trimming.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayDistinct() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}

// ArrayDistinctFn runs ArrayDistinct only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayDistinctFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.ArrayDistinct()))
	return ir
}

// ArrayDoesntContain fails if the value slice contains needle anywhere.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayDoesntContain(needle string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}

// ArrayDoesntContainFn is the dynamic variant of ArrayDoesntContain; resolves the needle per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayDoesntContainFn(fn func(ctx *ctxForm.Field[T]) (needle string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayDoesntContainFn(field.AdaptRuleArgs2[T, string, bool](fn)))
	return ir
}

// ArrayMaxCount fails if more than max non-empty items are present.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayMaxCount(max int) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}

// ArrayMaxCountFn is the dynamic variant of ArrayMaxCount; resolves the maximum per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayMaxCountFn(fn func(ctx *ctxForm.Field[T]) (max int, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayMaxCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// ArrayMinCount fails if fewer than min non-empty items are present.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayMinCount(min int) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}

// ArrayMinCountFn is the dynamic variant of ArrayMinCount; resolves the minimum per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) ArrayMinCountFn(fn func(ctx *ctxForm.Field[T]) (min int, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayMinCountFn(field.AdaptRuleArgs2[T, int, bool](fn)))
	return ir
}

// Alpha fails if any non-empty value contains a character that is not a letter (a-z, A-Z).
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) Alpha() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Alpha())
	return ir
}

// AlphaFn runs Alpha only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) AlphaFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Alpha()))
	return ir
}

// AlphaDash fails if any non-empty value contains a character other than letters, digits, hyphens, or underscores.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) AlphaDash() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.AlphaDash())
	return ir
}

// AlphaDashFn runs AlphaDash only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) AlphaDashFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.AlphaDash()))
	return ir
}

// AlphaNumeric fails if any non-empty value contains a character that is not a letter or digit.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) AlphaNumeric() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}

// AlphaNumericFn runs AlphaNumeric only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) AlphaNumericFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.AlphaNumeric()))
	return ir
}

// Ascii fails if any byte in any value exceeds the ASCII range (> 127).
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) Ascii() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Ascii())
	return ir
}

// AsciiFn runs Ascii only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) AsciiFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Ascii()))
	return ir
}

// DoesntEndWith fails if any non-empty value ends with one of the given suffixes.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) DoesntEndWith(suffixes ...string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}

// DoesntEndWithFn is the dynamic variant of DoesntEndWith; resolves the suffix set per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) DoesntEndWithFn(fn func(ctx *ctxForm.Field[T]) (suffixes []string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.DoesntEndWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// DoesntStartWith fails if any non-empty value begins with one of the given prefixes.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) DoesntStartWith(prefixes ...string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.DoesntStartWith(prefixes...))
	return ir
}

// DoesntStartWithFn is the dynamic variant of DoesntStartWith; resolves the prefix set per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) DoesntStartWithFn(fn func(ctx *ctxForm.Field[T]) (prefixes []string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.DoesntStartWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// Email fails if any non-empty value is not a valid RFC 5322 email address.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) Email() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Email())
	return ir
}

// EmailFn runs Email only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) EmailFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Email()))
	return ir
}

// EndsWith fails if any non-empty value does not end with at least one of the given suffixes.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) EndsWith(suffixes ...string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}

// EndsWithFn is the dynamic variant of EndsWith; resolves the suffix set per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) EndsWithFn(fn func(ctx *ctxForm.Field[T]) (suffixes []string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.EndsWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// IPAddress fails if any non-empty value is not a valid IPv4 or IPv6 address.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) IPAddress() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.IPAddress())
	return ir
}

// IPAddressFn runs IPAddress only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) IPAddressFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.IPAddress()))
	return ir
}

// JSON fails if any non-empty value is not valid JSON.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) JSON() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.JSON())
	return ir
}

// JSONFn runs JSON only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) JSONFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.JSON()))
	return ir
}

// Lowercase fails if any value is not entirely lowercase.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) Lowercase() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Lowercase())
	return ir
}

// LowercaseFn runs Lowercase only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) LowercaseFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Lowercase()))
	return ir
}

// StartsWith fails if any non-empty value does not begin with at least one of the given prefixes.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) StartsWith(prefixes ...string) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}

// StartsWithFn is the dynamic variant of StartsWith; resolves the prefix set per request.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) StartsWithFn(fn func(ctx *ctxForm.Field[T]) (prefixes []string, run bool)) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.StartsWithFn(field.AdaptRuleArgs2[T, []string, bool](fn)))
	return ir
}

// Uppercase fails if any value is not entirely uppercase.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) Uppercase() *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Uppercase())
	return ir
}

// UppercaseFn runs Uppercase only when the callback returns true.
func (ir *SelectColumnResolvable[T, SearchQuery, SortQuery]) UppercaseFn(fn func(ctx *ctxForm.Field[T]) bool) *SelectColumnResolvable[T, SearchQuery, SortQuery] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool](fn), rules.Uppercase()))
	return ir
}

// END GENERATED METHODS
