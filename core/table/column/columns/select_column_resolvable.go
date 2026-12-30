package columns

import (
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/auth/gate"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/internal/recordlookup"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/request"
	"github.com/goiridium/iridium/network/routes"
)

const maxInlineSelectBodyBytes = 64 << 10

// SelectColumnResolvable renders an existing form select inside a table cell.
// Its embedded field owns options, mutations, and validation rules.
type SelectColumnResolvable[T core.Model] struct {
	column.ColumnResolvable[T]
	SelectField *fields.SelectResolvable[T]
	AuthorizeFn func(ctx *ctxtable.InlineEdit[T]) bool
	UpdateFn    func(state string, ctx *ctxtable.InlineEdit[T]) error
}

// NewSelect builds a select column. It is editable only with
// UpdateUsing, which saves a selection, and where its authorization allows:
// without UpdateUsing every cell is read-only. The default authorization asks
// the model's "update" gate or policy, so a model with neither also needs
// AuthorizeUsing.
func NewSelect[T core.Model](name string) *SelectColumnResolvable[T] {
	RegisterSelectColumnResolvers[T]()
	return &SelectColumnResolvable[T]{
		ColumnResolvable: *column.NewColumnResolvable[T](name),
		SelectField:      fields.NewSelect[T](name),
		AuthorizeFn: func(ctx *ctxtable.InlineEdit[T]) bool {
			return gate.Can(ctx, "update", ctx.Model)
		},
	}
}

func (s *SelectColumnResolvable[T]) Resolve(ctx *ctxdriver.Column) column.IColumnConcrete[T] {
	return registry.MustResolveConcreteWithContext[*SelectColumnResolvable[T], *SelectColumnConcrete[T], *ctxdriver.Column](
		ctx, resolvers.SelectColumnResolver, s,
	)
}

// Field replaces the column's internal select with a copy of an existing form
// select configuration. This lets applications share options, rules, and field
// callbacks without sharing mutable resolver state between a form and table.
func (s *SelectColumnResolvable[T]) Field(selectField *fields.SelectResolvable[T]) *SelectColumnResolvable[T] {
	if selectField != nil {
		s.SelectField = selectField.Copy().(*fields.SelectResolvable[T])
	}
	return s
}

func (s *SelectColumnResolvable[T]) Options(options []collections.Pair[string, string]) *SelectColumnResolvable[T] {
	s.SelectField.Options(options)
	return s
}

func (s *SelectColumnResolvable[T]) OptionsFn(fn func(ctx *ctxform.Field[T]) ([]collections.Pair[string, string], error)) *SelectColumnResolvable[T] {
	s.SelectField.OptionsFn(fn)
	return s
}

func (s *SelectColumnResolvable[T]) OptionsUnordered(options map[string]string) *SelectColumnResolvable[T] {
	s.SelectField.OptionsUnordered(options)
	return s
}

func (s *SelectColumnResolvable[T]) Placeholder(value string) *SelectColumnResolvable[T] {
	s.SelectField.Placeholder(value)
	return s
}

func (s *SelectColumnResolvable[T]) Nullable(on ...bool) *SelectColumnResolvable[T] {
	s.SelectField.Nullable(on...)
	return s
}

// SelectSearchable enables client-side searching inside the select. The
// column's Searchable method controls table-wide searching.
func (s *SelectColumnResolvable[T]) SelectSearchable(on ...bool) *SelectColumnResolvable[T] {
	s.SelectField.Searchable(on...)
	return s
}

// Scrollable caps the dropdown's height (the default).
func (s *SelectColumnResolvable[T]) Scrollable(on ...bool) *SelectColumnResolvable[T] {
	s.SelectField.Scrollable(on...)
	return s
}

// NoScroll lets the dropdown grow to fit every option instead of scrolling.
func (s *SelectColumnResolvable[T]) NoScroll(on ...bool) *SelectColumnResolvable[T] {
	s.SelectField.NoScroll(on...)
	return s
}

func (s *SelectColumnResolvable[T]) Disabled(on ...bool) *SelectColumnResolvable[T] {
	s.SelectField.Disabled(on...)
	return s
}

func (s *SelectColumnResolvable[T]) DisabledFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	s.SelectField.DisabledFn(fn)
	return s
}

func (s *SelectColumnResolvable[T]) ReadOnly(on ...bool) *SelectColumnResolvable[T] {
	s.SelectField.ReadOnly(on...)
	return s
}

func (s *SelectColumnResolvable[T]) ReadOnlyFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	s.SelectField.ReadOnlyFn(fn)
	return s
}

// FieldHidden hides the underlying select input while keeping the column
// itself visible. To hide the whole column from the table use Exclude.
func (s *SelectColumnResolvable[T]) FieldHidden(on ...bool) *SelectColumnResolvable[T] {
	s.SelectField.Hidden(on...)
	return s
}

// FieldHiddenFn is the callback variant of FieldHidden.
func (s *SelectColumnResolvable[T]) FieldHiddenFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	s.SelectField.HiddenFn(fn)
	return s
}

func (s *SelectColumnResolvable[T]) MutateStateBeforeValidation(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *SelectColumnResolvable[T] {
	s.SelectField.MutateStateBeforeValidation(fn)
	return s
}

func (s *SelectColumnResolvable[T]) AfterStateUpdated(fn func(state string, ctx *ctxform.Field[T]) (string, error)) *SelectColumnResolvable[T] {
	s.SelectField.AfterStateUpdated(fn)
	return s
}

// AuthorizeUsing controls both whether a cell is editable and whether its POST
// is accepted. The default checks the model's "update" gate or policy, and
// denies a model with neither. A column without UpdateUsing is never editable.
func (s *SelectColumnResolvable[T]) AuthorizeUsing(fn func(ctx *ctxtable.InlineEdit[T]) bool) *SelectColumnResolvable[T] {
	s.AuthorizeFn = fn
	return s
}

// UpdateUsing persists a validated scalar selection, and makes the column
// editable: without it every cell is read-only. It is intentionally explicit
// so custom stores can perform an atomic field update when required.
func (s *SelectColumnResolvable[T]) UpdateUsing(fn func(state string, ctx *ctxtable.InlineEdit[T]) error) *SelectColumnResolvable[T] {
	s.UpdateFn = fn
	return s
}

func (s *SelectColumnResolvable[T]) HandleInlineUpdate(w http.ResponseWriter, r *http.Request, modelDriver driver.IDriver[T]) {
	r = callbackerr.Request(r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	r.Body = http.MaxBytesReader(w, r.Body, maxInlineSelectBodyBytes)
	if err := r.ParseForm(); err != nil {
		i18n.Error(r.Context(), w, "errors.inline_invalid", http.StatusBadRequest)
		return
	}

	model, err := modelDriver.FindByID(r.Context(), r.PathValue(routes.TableRowParam))
	if err != nil || model == nil {
		err = &driver.RecordLookupError{Param: routes.TableRowParam, Err: err}
		recordlookup.Log("inline select", err)
		failInlineEdit(w, r, err)
		return
	}
	state := r.PostForm[s.GetKey()]
	if len(state) == 0 {
		state = []string{""}
	}

	tableRequest := inlineEditTableRequest(r)
	inlineCtx := newInlineEditContext(r, w, model, modelDriver, s.GetKey(), state, tableRequest)
	if s.AuthorizeFn == nil || !s.AuthorizeFn(inlineCtx) {
		i18n.Error(r.Context(), w, "errors.forbidden", http.StatusForbidden)
		return
	}
	if s.UpdateFn == nil {
		i18n.Error(r.Context(), w, "errors.inline_not_configured", http.StatusInternalServerError)
		return
	}

	fieldCtx := newInlineSelectFieldContext(r, w, model, modelDriver, s.GetKey(), state, true)
	locked := s.SelectField.HiddenBool.Get(fieldCtx) || s.SelectField.DisabledBool.Get(fieldCtx) || s.SelectField.ReadOnlyBool.Get(fieldCtx)
	// A callback that failed (the field's HiddenFn, say) left a zero value:
	// nothing is decided from it.
	if err := callbackerr.Err(r.Context()); err != nil {
		failInlineEdit(w, r, err)
		return
	}
	if locked {
		i18n.Error(r.Context(), w, "errors.forbidden", http.StatusForbidden)
		return
	}

	mutated := state
	if mutate := s.SelectField.MutateStateBeforeValidateFn; mutate != nil {
		if mutated, err = mutate(state, fieldCtx); err != nil {
			report.Failed(r, "inline select validation", err)
			i18n.Error(r.Context(), w, "errors.inline_validate", http.StatusUnprocessableEntity)
			return
		}
	}
	if err := fieldCtx.SetArr(s.GetKey(), mutated); err != nil {
		i18n.Error(r.Context(), w, "errors.inline_validate", http.StatusUnprocessableEntity)
		return
	}
	// The cell in the answer posts its next change where this one went. The
	// panel's path is no longer in r.
	route := fieldCtx.PanelPath() + r.URL.EscapedPath()
	concrete := s.resolveField(fieldCtx, model, mutated, r.PathValue(routes.TableRowParam), r.URL.Query().Get("feid"), route, true, tableRequest)
	if err := callbackerr.Err(r.Context()); err != nil {
		failInlineEdit(w, r, err)
		return
	}
	if concrete.HasFailedValidation() {
		renderInlineField(w, r, concrete.Component())
		return
	}

	updated := mutated
	if update := s.SelectField.AfterStateUpdatedFn; update != nil {
		if updated, err = update(mutated, fieldCtx); err != nil {
			report.Failed(r, "inline select update", err)
			i18n.Error(r.Context(), w, "errors.inline_update", http.StatusUnprocessableEntity)
			return
		}
	}
	if len(updated) == 0 {
		updated = []string{""}
	}
	if err := fieldCtx.SetArr(s.GetKey(), updated); err != nil {
		i18n.Error(r.Context(), w, "errors.inline_update", http.StatusUnprocessableEntity)
		return
	}
	concrete = s.resolveField(fieldCtx, model, updated, r.PathValue(routes.TableRowParam), r.URL.Query().Get("feid"), route, true, tableRequest)
	if err := callbackerr.Err(r.Context()); err != nil {
		failInlineEdit(w, r, err)
		return
	}
	if concrete.HasFailedValidation() {
		renderInlineField(w, r, concrete.Component())
		return
	}
	// The select drops a value that is not among its options before it
	// validates, so a value outside them (one this user may not pick) passes
	// validation. Store only a value the field kept.
	if !slices.Equal(concrete.GetValue(), updated) {
		i18n.Error(r.Context(), w, "errors.inline_validate", http.StatusUnprocessableEntity)
		return
	}
	inlineCtx.State = updated
	if err := s.UpdateFn(updated[0], inlineCtx); err != nil {
		report.Failed(r, "inline select save", err)
		i18n.Error(r.Context(), w, "errors.inline_save", coreNet.ErrorStatus(err))
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	finalCtx := newInlineSelectFieldContext(r, w, model, modelDriver, s.GetKey(), updated, false)
	renderInlineField(w, r, s.resolveField(finalCtx, model, updated, r.PathValue(routes.TableRowParam), r.URL.Query().Get("feid"), route, true, tableRequest).Component())
}

// renderInlineField answers an inline edit with its field, unless a builder
// callback failed the request (callbackerr) before or while it rendered.
func renderInlineField(w http.ResponseWriter, r *http.Request, comp templ.Component) {
	if err := callbackerr.Render(r.Context(), w, comp); err != nil {
		if failed := callbackerr.Err(r.Context()); failed != nil {
			failInlineEdit(w, r, failed)
		}
	}
}

// failInlineEdit answers an inline edit that a builder callback (callbackerr)
// or the lookup of its record failed with the error, as a 500 unless the error
// declares another status.
func failInlineEdit(w http.ResponseWriter, r *http.Request, err error) {
	report.Failed(r, "inline select", err)
	coreNet.DropHandlerHeaders(w.Header())
	i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(err), coreNet.ErrorStatus(err))
}

func (s *SelectColumnResolvable[T]) resolveField(ctx *ctxform.Field[T], model *T, state []string, rowID string, tableFEID string, updateRoute string, editable bool, tableRequest request.TableRequest) field.IField {
	copyField := s.SelectField.Copy().(*fields.SelectResolvable[T])
	copyField.HiddenBool = s.SelectField.HiddenBool
	copyField.IDStr = fieldutil.SanitizeNameToID(tableFEID+"-"+s.GetKey()) + "-" + fieldutil.SanitizeKeyToID(rowID)
	tools.SetFieldValue(&copyField.LabelStr, "")
	tools.SetFieldValue(&copyField.DescriptionStr, "")
	tools.SetFieldValue(&copyField.TooltipStr, "")

	// The cell shows no label, so the column's header names it.
	named := templ.Attributes(tools.MergeMaps(copyField.AttributesMap.Get(ctx), templ.Attributes{
		"aria-labelledby": column.HeaderLabelID(tableFEID, s.GetKey()),
	}))
	tools.SetFieldValue(&copyField.AttributesMap, named)

	inlineCtx := newInlineEditContext(ctx.Request, ctx.Writer, model, ctx.Driver, s.GetKey(), state, tableRequest)
	canEdit := editable && updateRoute != "" && s.UpdateFn != nil && s.AuthorizeFn != nil && s.AuthorizeFn(inlineCtx)
	if !canEdit {
		copyField.Disabled()
	} else {
		route := strings.ReplaceAll(updateRoute, "{column}", url.PathEscape(s.GetKey()))
		route = strings.ReplaceAll(route, "{id}", routes.Segment(rowID))
		if tableFEID != "" {
			route += "?feid=" + url.QueryEscape(tableFEID)
		}
		attrs := templ.Attributes{
			"hx-post":    route,
			"hx-trigger": "change",
			"hx-target":  "closest td",
			"hx-swap":    "innerHTML",
			"hx-disable": "closest .ir-select",
			// Marks the control to put back when its save fails
			// (static/js/utils/inline_edit.js).
			"data-inline-edit": true,
		}
		merged := templ.Attributes(tools.MergeMaps(copyField.AttributesMap.Get(ctx), attrs))
		tools.SetFieldValue(&copyField.AttributesMap, merged)
	}
	_ = ctx.SetArr(s.GetKey(), state)
	concrete := copyField.Resolve(ctx)
	// Inline selects accept fresh server attributes during table morphs so
	// per-row authorization changes are reflected by the trigger immediately.
	// The table header already labels the field. Keep the required rule active,
	// but do not render a second label and asterisk inside every cell.
	switch c := concrete.(type) {
	case *fields.SelectConcrete:
		c.MorphBool = true
		c.RequiredBool = false
	case *fields.SelectNativeConcrete:
		c.RequiredBool = false
	}
	return concrete
}

func newInlineEditContext[T core.Model](r *http.Request, w http.ResponseWriter, model *T, modelDriver driver.IDriver[T], key string, state []string, tableRequest request.TableRequest) *ctxtable.InlineEdit[T] {
	return &ctxtable.InlineEdit[T]{
		Context:      ctxbase.NewContext(r, w),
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

func newInlineSelectFieldContext[T core.Model](r *http.Request, w http.ResponseWriter, model *T, modelDriver driver.IDriver[T], key string, state []string, validate bool) *ctxform.Field[T] {
	stateInstance := formstate.NewWithIdentity(formstate.Identity{
		Operation: enum.FormOperationEdit.String(),
		RecordID:  core.GetID(model),
	})
	_ = stateInstance.SetPresent(key, state)
	formSubmit := ctxform.NewFormSubmitContextWithTargetID(
		r, w, model, enum.FormOperationEdit.String(), core.GetID(model), modelDriver,
	)
	formSubmit.SetState(stateInstance)
	ctx := &ctxform.Field[T]{
		FormSubmit:       *formSubmit,
		WillValidateBool: validate,
	}
	// "." names the field itself, as in a form field's context.
	statePath := func(path string) string {
		if path == "." {
			return key
		}
		return path
	}
	getState := func(path string) []string {
		value, ok := stateInstance.Get(statePath(path))
		if !ok {
			return nil
		}
		switch value.Kind() {
		case formstate.KindPresent:
			return value.Values()
		case formstate.KindNull:
			return []string{""}
		case formstate.KindInvalid:
			return value.Raw()
		default:
			return nil
		}
	}
	ctx.GetFn = func(path string, _ bool) (string, error) {
		values := getState(path)
		if len(values) == 0 {
			return "", nil
		}
		return values[0], nil
	}
	ctx.GetArrFn = func(path string, _ bool) ([]string, error) {
		return getState(path), nil
	}
	ctx.SetFn = func(path, value string) error {
		return stateInstance.SetPresent(statePath(path), []string{value})
	}
	ctx.SetArrFn = func(path string, value []string) error {
		return stateInstance.SetPresent(statePath(path), value)
	}
	var failures []string
	ctx.FailFn = func(message string) { failures = append(failures, message) }
	ctx.PendingFailuresFn = func() []string { return failures }
	return ctx
}

// GENERATED METHODS - DO NOT EDIT MANUALLY
// Generated by: go run internal/cmd/genbuilders/main.go
// To regenerate: go generate ./...

// State will apply the following string value to all cells in this column. For dynamic values, use StateFn.
func (tcr *SelectColumnResolvable[T]) State(value string) *SelectColumnResolvable[T] {
	tcr.StateCallbackFn = func(val string, ctx *ctxdriver.TableCell[T]) string {
		return value
	}
	return tcr
}

// StateFn allows you to modify the original state of this column's cell's value.
// For example, you can use this to apply a dynamic value based on the current request, or the current model instance for this row.
// A field that holds a list gives its items as one text ("lighting, sale"), and one by one in ctx.Values.
func (tcr *SelectColumnResolvable[T]) StateFn(fn func(value string, ctx *ctxdriver.TableCell[T]) (string, error)) *SelectColumnResolvable[T] {
	tcr.StateCallbackFn = column.StateCallback("StateFn", fn)
	return tcr
}

// StateFnAs is StateFn for a value read as the type S its callback names: a time.Time for a time, an int for a
// count, a []string for a list. A value that doesn't read as an S is shown as it is.
func (tcr *SelectColumnResolvable[T]) StateFnAs[S column.StateValue](fn func(value S, ctx *ctxdriver.TableCell[T]) (string, error)) *SelectColumnResolvable[T] {
	tcr.StateCallbackFn = column.StateCallback("StateFnAs", column.TypedState(fn))
	return tcr
}

// Relationship names a relation this column reads, so the driver loads it with the rows (the GORM driver preloads
// it). Use it when the key isn't a path through the relation, as for a CustomColumn showing the relation's fields
// from its StateFn; a dotted key ("Customer.Company.Name") already loads each relation it passes through.
func (tcr *SelectColumnResolvable[T]) Relationship(name string) *SelectColumnResolvable[T] {
	tcr.RelationshipNameStr = name
	return tcr
}

// ComponentAttributes allows you to specify the attributes directly on this column's component. This contrasts CellAttributes which allows you to set attributes directly
// on the cell's <td> tag. For example, for a BadgeColumn, you can use ComponentAttributes to directly set a style attribute to change its colour.
func (tcr *SelectColumnResolvable[T]) ComponentAttributes(attrs templ.Attributes) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.ComponentAttributeMap, attrs)
	return tcr
}

// ComponentAttributesFn is a callback alias for ComponentAttributes
func (tcr *SelectColumnResolvable[T]) ComponentAttributesFn(fn func(ctx *ctxdriver.TableCell[T]) (templ.Attributes, error)) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.ComponentAttributeMap, fn)
	return tcr
}

// CellAttributes will apply the following attributes to all cells in this column.
func (tcr *SelectColumnResolvable[T]) CellAttributes(attrs templ.Attributes) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.CellAttributesMap, attrs)
	return tcr
}

// CellAttributesFn allows you to modify the original attributes of this column's cell. This can be done on a cell-by-cell basis for this column.
// For example, you can use this to apply a dynamic class based on the current request, or the current model instance for this row.
func (tcr *SelectColumnResolvable[T]) CellAttributesFn(fn func(ctx *ctxdriver.TableCell[T]) (templ.Attributes, error)) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.CellAttributesMap, fn)
	return tcr
}

// CellTooltip sets explanatory text shown when a cell in this column is hovered or focused.
func (tcr *SelectColumnResolvable[T]) CellTooltip(tooltip string) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.CellTooltipStr, tooltip)
	return tcr
}

// CellTooltipFn resolves explanatory text for each cell in this column.
func (tcr *SelectColumnResolvable[T]) CellTooltipFn(fn func(ctx *ctxdriver.TableCell[T]) (string, error)) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.CellTooltipStr, fn)
	return tcr
}

// ClickToCopy makes the cell copy its displayed value to the clipboard when clicked.
func (tcr *SelectColumnResolvable[T]) ClickToCopy(on ...bool) *SelectColumnResolvable[T] {
	tcr.ClickToCopyBool = len(on) == 0 || on[0]
	return tcr
}

// Label sets the column's heading. Without one, the heading is the column's
// name in words: "First name" for FirstName, "City" for Address.City.
func (tcr *SelectColumnResolvable[T]) Label(label string) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.LabelStr, label)
	return tcr
}

// LabelFn is a callback wrapper for Label
func (tcr *SelectColumnResolvable[T]) LabelFn(fn func(ctx *ctxdriver.Column) (string, error)) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.LabelStr, fn)
	return tcr
}

// Tooltip sets explanatory text shown when the column header is hovered or focused.
func (tcr *SelectColumnResolvable[T]) Tooltip(tooltip string) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.TooltipStr, tooltip)
	return tcr
}

// TooltipFn resolves the column header tooltip per request.
func (tcr *SelectColumnResolvable[T]) TooltipFn(fn func(ctx *ctxdriver.Column) (string, error)) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.TooltipStr, fn)
	return tcr
}

// Toggleable allows users to toggle the visiblity (client side) of this column on and off
func (tcr *SelectColumnResolvable[T]) Toggleable(on ...bool) *SelectColumnResolvable[T] {
	tcr.ToggleableBool = len(on) == 0 || on[0]
	return tcr
}

// HiddenByDefault hides this column until the user shows it, and makes it Toggleable so they can.
// HiddenByDefault(false) shows it by default and leaves Toggleable as it is.
func (tcr *SelectColumnResolvable[T]) HiddenByDefault(on ...bool) *SelectColumnResolvable[T] {
	if len(on) > 0 && !on[0] {
		tcr.HiddenByDefaultBool = false
		return tcr
	}
	tcr.ToggleableBool = true
	tcr.HiddenByDefaultBool = true
	return tcr
}

// Resizable lets the user drag this column's right edge to change its width.
// Widths are applied client-side and persisted in the URL so they survive a reload.
func (tcr *SelectColumnResolvable[T]) Resizable(on ...bool) *SelectColumnResolvable[T] {
	tcr.ResizableBool = len(on) == 0 || on[0]
	return tcr
}

// MaxTextWidth limits the column's displayed width in pixels and truncates overflowing content.
func (tcr *SelectColumnResolvable[T]) MaxTextWidth(width int) *SelectColumnResolvable[T] {
	if width < 0 {
		width = 0
	}
	tcr.MaxTextWidthPxInt = width
	return tcr
}

// Exclude permanently hides this column server-side. It will never be sent to the frontend.
func (tcr *SelectColumnResolvable[T]) Exclude(on ...bool) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.HiddenBool, len(on) == 0 || on[0])
	return tcr
}

// ExcludeFn hides this column server-side when the provided callback returns true.
func (tcr *SelectColumnResolvable[T]) ExcludeFn(fn func(ctx *ctxdriver.Column) (bool, error)) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.HiddenBool, fn)
	return tcr
}

// Include makes the column visible after shared configuration has excluded it.
func (tcr *SelectColumnResolvable[T]) Include(on ...bool) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.HiddenBool, len(on) > 0 && !on[0])
	return tcr
}

// IncludeFn makes the column visible when the provided callback returns true.
func (tcr *SelectColumnResolvable[T]) IncludeFn(fn func(ctx *ctxdriver.Column) (bool, error)) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.HiddenBool, tools.NotFn(fn))
	return tcr
}

// Sortable allows you to make this column sortable. Iridium's drivers provide default sorting for most columns. Register a
// custom sort query on your driver with driver.WithSort(name, ...) (see GormDriver.WithSort / SliceDriver.WithSort).
func (tcr *SelectColumnResolvable[T]) Sortable(on ...bool) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.SortableBool, len(on) == 0 || on[0])
	return tcr
}

// SortableFn is a callback wrapper for Sortable. You can dynamically make this column sortable based on the current request, or the current model instance for this row for example.
func (tcr *SelectColumnResolvable[T]) SortableFn(fn func(ctx *ctxdriver.Column) (bool, error)) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.SortableBool, fn)
	return tcr
}

// Searchable allows you to make this column searchable. Iridium's drivers provide default searching for most columns. Register a
// custom search query on your driver with driver.WithSearch(name, ...) (see GormDriver.WithSearch / SliceDriver.WithSearch).
func (tcr *SelectColumnResolvable[T]) Searchable(on ...bool) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.SearchableBool, len(on) == 0 || on[0])
	return tcr
}

// SearchableFn is a callback wrapper for Searchable. You can dynamically make this column searchable based on the current request, or the current model instance for this row for example.
func (tcr *SelectColumnResolvable[T]) SearchableFn(fn func(ctx *ctxdriver.Column) (bool, error)) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&tcr.SearchableBool, fn)
	return tcr
}

// ExactLength fails if any non-empty value is not exactly length runes.
func (ir *SelectColumnResolvable[T]) ExactLength(length int) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ExactLength(length))
	return ir
}

// ExactLengthFn is the dynamic variant of ExactLength; resolves the required length per request.
func (ir *SelectColumnResolvable[T]) ExactLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ExactLengthFn(field.AdaptRuleArgs2[T, int]("ExactLengthFn", fn)))
	return ir
}

// In fails if any non-empty value is not in the allowed set.
func (ir *SelectColumnResolvable[T]) In(allowed ...string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.In(allowed))
	return ir
}

// InFn is the dynamic variant of In; resolves the allowed set and run flag per request.
func (ir *SelectColumnResolvable[T]) InFn(fn func(ctx *ctxform.Field[T]) (allowed []string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.InFn(field.AdaptRuleArgs2[T, []string]("InFn", fn)))
	return ir
}

// Is fails if the submitted values differ from expected — useful for asserting a readonly field was not tampered with.
func (ir *SelectColumnResolvable[T]) Is(expected []string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Is(expected))
	return ir
}

// IsFn is the dynamic variant of Is; resolves the expected values per request.
func (ir *SelectColumnResolvable[T]) IsFn(fn func(ctx *ctxform.Field[T]) (expected []string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.IsFn(field.AdaptRuleArgs2[T, []string]("IsFn", fn)))
	return ir
}

// LengthBetween fails if any non-empty value's rune count is outside [min, max].
func (ir *SelectColumnResolvable[T]) LengthBetween(min, max int) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.LengthBetween(min, max))
	return ir
}

// LengthBetweenFn is the dynamic variant of LengthBetween; resolves min and max per request.
func (ir *SelectColumnResolvable[T]) LengthBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max int, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.LengthBetweenFn(field.AdaptRuleArgs3[T, int, int]("LengthBetweenFn", fn)))
	return ir
}

// MaxLength fails if any non-empty value exceeds length runes.
func (ir *SelectColumnResolvable[T]) MaxLength(length int) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.MaxLength(length))
	return ir
}

// MaxLengthFn is the dynamic variant of MaxLength; resolves the limit per request.
func (ir *SelectColumnResolvable[T]) MaxLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.MaxLengthFn(field.AdaptRuleArgs2[T, int]("MaxLengthFn", fn)))
	return ir
}

// MinLength fails if any non-empty value is shorter than length runes.
func (ir *SelectColumnResolvable[T]) MinLength(length int) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.MinLength(length))
	return ir
}

// MinLengthFn is the dynamic variant of MinLength; resolves the minimum per request.
func (ir *SelectColumnResolvable[T]) MinLengthFn(fn func(ctx *ctxform.Field[T]) (length int, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.MinLengthFn(field.AdaptRuleArgs2[T, int]("MinLengthFn", fn)))
	return ir
}

// NoImplicitRules disables the validation rules this field adds on its own
// (its type's, such as an email input's, and those of limits such as
// MaxLength), wherever it is called in the chain.
func (ir *SelectColumnResolvable[T]) NoImplicitRules(on ...bool) *SelectColumnResolvable[T] {
	ir.SelectField.ImplicitRulesBool = len(on) > 0 && !on[0]
	return ir
}

// NotIn fails if any non-empty value appears in the disallowed set.
func (ir *SelectColumnResolvable[T]) NotIn(disallowed ...string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.NotIn(disallowed))
	return ir
}

// NotInFn is the dynamic variant of NotIn; resolves the disallowed set and run flag per request.
func (ir *SelectColumnResolvable[T]) NotInFn(fn func(ctx *ctxform.Field[T]) (disallowed []string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.NotInFn(field.AdaptRuleArgs2[T, []string]("NotInFn", fn)))
	return ir
}

// Prohibited fails if any non-empty value is submitted for this field.
func (r *SelectColumnResolvable[T]) Prohibited() *SelectColumnResolvable[T] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Prohibited())
	return r
}

// ProhibitedFn runs Prohibited only when the callback returns true.
func (r *SelectColumnResolvable[T]) ProhibitedFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ProhibitedFn", fn), rules.Prohibited()))
	return r
}

// Prohibits fails if this field has a value and the named other field also has a value.
func (r *SelectColumnResolvable[T]) Prohibits(other string) *SelectColumnResolvable[T] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Prohibits(other))
	return r
}

// ProhibitsFn is the dynamic variant of Prohibits; resolves the other field name per request.
func (r *SelectColumnResolvable[T]) ProhibitsFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *SelectColumnResolvable[T] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.ProhibitsFn(field.AdaptRuleArgs2[T, string]("ProhibitsFn", fn)))
	return r
}

// Required marks this field as required and fails if no non-blank value is submitted.
// Also shows a red asterisk indicator on the field label. Required(false) leaves the
// field optional, dropping the rule an earlier Required added.
func (r *SelectColumnResolvable[T]) Required(on ...bool) *SelectColumnResolvable[T] {
	if len(on) > 0 && !on[0] {
		tools.SetFieldValue(&r.SelectField.RequiredBool, false)
		r.SelectField.ValidationRulesArr = rules.WithoutRequired(r.SelectField.ValidationRulesArr)
		return r
	}
	tools.SetFieldValue(&r.SelectField.RequiredBool, true)
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Required())
	return r
}

// RequiredFn conditionally marks the field required based on the callback's return value.
// Drives both the asterisk indicator and the validation rule per request.
func (r *SelectColumnResolvable[T]) RequiredFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	tools.SetFieldValue(&r.SelectField.RequiredBool, fn)
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("RequiredFn", fn), rules.Required()))
	return r
}

// Rules adds validation rules to run against this field's value, after the
// rules set so far (Required, Email, earlier Rules calls, ...).
func (r *SelectColumnResolvable[T]) Rules(fns ...*rules.Rule) *SelectColumnResolvable[T] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, fns...)
	return r
}

// RulesFn adds rules computed for each request, run alongside the field's other rules (Required, Rules, ...); it replaces none of them. The dynamic counterpart of Rules(...).
func (r *SelectColumnResolvable[T]) RulesFn(fn func(ctx *ctxform.Field[T]) ([]*rules.Rule, error)) *SelectColumnResolvable[T] {
	r.SelectField.ValidationRulesArr = append(r.SelectField.ValidationRulesArr, rules.Dynamic(field.AdaptRuleCtx[T, []*rules.Rule]("RulesFn", fn)))
	return r
}

// Same fails if this field's values do not exactly match the values of the named other field.
func (ir *SelectColumnResolvable[T]) Same(other string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Same(other))
	return ir
}

// SameFn is the dynamic variant of Same; resolves the other field name per request.
func (ir *SelectColumnResolvable[T]) SameFn(fn func(ctx *ctxform.Field[T]) (other string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.SameFn(field.AdaptRuleArgs2[T, string]("SameFn", fn)))
	return ir
}

// Single fails if more than one value is provided.
func (ir *SelectColumnResolvable[T]) Single() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Single())
	return ir
}

// SingleFn runs Single only when the callback returns true.
func (ir *SelectColumnResolvable[T]) SingleFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("SingleFn", fn), rules.Single()))
	return ir
}

// ValidateFn adds a custom validator to this field. The text of the error it
// returns is shown to the user under the field, as it is, so log an internal
// failure and return rules.NewValidationError with a message written for the
// user.
func (ir *SelectColumnResolvable[T]) ValidateFn(fn rules.CustomValidationCallback[T]) *SelectColumnResolvable[T] {
	ir.SelectField.CustomValidationRulesArr = append(ir.SelectField.CustomValidationRulesArr, rules.Custom[T](fn))
	return ir
}

// ArrayContains fails if the value slice does not contain needle at least once.
func (ir *SelectColumnResolvable[T]) ArrayContains(needle string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayContains(needle))
	return ir
}

// ArrayContainsFn is the dynamic variant of ArrayContains; resolves the needle per request.
func (ir *SelectColumnResolvable[T]) ArrayContainsFn(fn func(ctx *ctxform.Field[T]) (needle string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayContainsFn(field.AdaptRuleArgs2[T, string]("ArrayContainsFn", fn)))
	return ir
}

// ArrayCount fails if the number of items in the slice is not exactly count.
func (ir *SelectColumnResolvable[T]) ArrayCount(count int) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayCount(count))
	return ir
}

// ArrayCountFn is the dynamic variant of ArrayCount; resolves the required count per request.
func (ir *SelectColumnResolvable[T]) ArrayCountFn(fn func(ctx *ctxform.Field[T]) (count int, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayCountFn(field.AdaptRuleArgs2[T, int]("ArrayCountFn", fn)))
	return ir
}

// ArrayCountBetween fails if the number of non-empty items is outside [min, max].
func (ir *SelectColumnResolvable[T]) ArrayCountBetween(min, max int) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayCountBetween(min, max))
	return ir
}

// ArrayCountBetweenFn is the dynamic variant of ArrayCountBetween; resolves min and max per request.
func (ir *SelectColumnResolvable[T]) ArrayCountBetweenFn(fn func(ctx *ctxform.Field[T]) (min, max int, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayCountBetweenFn(field.AdaptRuleArgs3[T, int, int]("ArrayCountBetweenFn", fn)))
	return ir
}

// ArrayDistinct fails if any two non-empty items in the slice are equal after trimming.
func (ir *SelectColumnResolvable[T]) ArrayDistinct() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayDistinct())
	return ir
}

// ArrayDistinctFn runs ArrayDistinct only when the callback returns true.
func (ir *SelectColumnResolvable[T]) ArrayDistinctFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("ArrayDistinctFn", fn), rules.ArrayDistinct()))
	return ir
}

// ArrayDoesntContain fails if the value slice contains needle anywhere.
func (ir *SelectColumnResolvable[T]) ArrayDoesntContain(needle string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayDoesntContain(needle))
	return ir
}

// ArrayDoesntContainFn is the dynamic variant of ArrayDoesntContain; resolves the needle per request.
func (ir *SelectColumnResolvable[T]) ArrayDoesntContainFn(fn func(ctx *ctxform.Field[T]) (needle string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayDoesntContainFn(field.AdaptRuleArgs2[T, string]("ArrayDoesntContainFn", fn)))
	return ir
}

// ArrayMaxCount fails if more than max non-empty items are present.
func (ir *SelectColumnResolvable[T]) ArrayMaxCount(max int) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayMaxCount(max))
	return ir
}

// ArrayMaxCountFn is the dynamic variant of ArrayMaxCount; resolves the maximum per request.
func (ir *SelectColumnResolvable[T]) ArrayMaxCountFn(fn func(ctx *ctxform.Field[T]) (max int, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayMaxCountFn(field.AdaptRuleArgs2[T, int]("ArrayMaxCountFn", fn)))
	return ir
}

// ArrayMinCount fails if fewer than min non-empty items are present.
func (ir *SelectColumnResolvable[T]) ArrayMinCount(min int) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayMinCount(min))
	return ir
}

// ArrayMinCountFn is the dynamic variant of ArrayMinCount; resolves the minimum per request.
func (ir *SelectColumnResolvable[T]) ArrayMinCountFn(fn func(ctx *ctxform.Field[T]) (min int, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.ArrayMinCountFn(field.AdaptRuleArgs2[T, int]("ArrayMinCountFn", fn)))
	return ir
}

// Alpha fails if any non-empty value contains a character that is not a letter (a-z, A-Z).
func (ir *SelectColumnResolvable[T]) Alpha() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Alpha())
	return ir
}

// AlphaFn runs Alpha only when the callback returns true.
func (ir *SelectColumnResolvable[T]) AlphaFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaFn", fn), rules.Alpha()))
	return ir
}

// AlphaDash fails if any non-empty value contains a character other than letters, digits, hyphens, or underscores.
func (ir *SelectColumnResolvable[T]) AlphaDash() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.AlphaDash())
	return ir
}

// AlphaDashFn runs AlphaDash only when the callback returns true.
func (ir *SelectColumnResolvable[T]) AlphaDashFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaDashFn", fn), rules.AlphaDash()))
	return ir
}

// AlphaNumeric fails if any non-empty value contains a character that is not a letter or digit.
func (ir *SelectColumnResolvable[T]) AlphaNumeric() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.AlphaNumeric())
	return ir
}

// AlphaNumericFn runs AlphaNumeric only when the callback returns true.
func (ir *SelectColumnResolvable[T]) AlphaNumericFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AlphaNumericFn", fn), rules.AlphaNumeric()))
	return ir
}

// Ascii fails if any byte in any value exceeds the ASCII range (> 127).
func (ir *SelectColumnResolvable[T]) Ascii() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Ascii())
	return ir
}

// AsciiFn runs Ascii only when the callback returns true.
func (ir *SelectColumnResolvable[T]) AsciiFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("AsciiFn", fn), rules.Ascii()))
	return ir
}

// DoesntEndWith fails if any non-empty value ends with one of the given suffixes.
func (ir *SelectColumnResolvable[T]) DoesntEndWith(suffixes ...string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.DoesntEndWith(suffixes...))
	return ir
}

// DoesntEndWithFn is the dynamic variant of DoesntEndWith; resolves the suffix set per request.
func (ir *SelectColumnResolvable[T]) DoesntEndWithFn(fn func(ctx *ctxform.Field[T]) (suffixes []string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.DoesntEndWithFn(field.AdaptRuleArgs2[T, []string]("DoesntEndWithFn", fn)))
	return ir
}

// DoesntStartWith fails if any non-empty value begins with one of the given prefixes.
func (ir *SelectColumnResolvable[T]) DoesntStartWith(prefixes ...string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.DoesntStartWith(prefixes...))
	return ir
}

// DoesntStartWithFn is the dynamic variant of DoesntStartWith; resolves the prefix set per request.
func (ir *SelectColumnResolvable[T]) DoesntStartWithFn(fn func(ctx *ctxform.Field[T]) (prefixes []string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.DoesntStartWithFn(field.AdaptRuleArgs2[T, []string]("DoesntStartWithFn", fn)))
	return ir
}

// Email fails if any non-empty value is not a valid RFC 5322 email address.
func (ir *SelectColumnResolvable[T]) Email() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Email())
	return ir
}

// EmailFn runs Email only when the callback returns true.
func (ir *SelectColumnResolvable[T]) EmailFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("EmailFn", fn), rules.Email()))
	return ir
}

// EndsWith fails if any non-empty value does not end with at least one of the given suffixes.
func (ir *SelectColumnResolvable[T]) EndsWith(suffixes ...string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.EndsWith(suffixes...))
	return ir
}

// EndsWithFn is the dynamic variant of EndsWith; resolves the suffix set per request.
func (ir *SelectColumnResolvable[T]) EndsWithFn(fn func(ctx *ctxform.Field[T]) (suffixes []string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.EndsWithFn(field.AdaptRuleArgs2[T, []string]("EndsWithFn", fn)))
	return ir
}

// IPAddress fails if any non-empty value is not a valid IPv4 or IPv6 address.
func (ir *SelectColumnResolvable[T]) IPAddress() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.IPAddress())
	return ir
}

// IPAddressFn runs IPAddress only when the callback returns true.
func (ir *SelectColumnResolvable[T]) IPAddressFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("IPAddressFn", fn), rules.IPAddress()))
	return ir
}

// IPAddressWithPort fails if any non-empty value is not a valid IP address with a port.
func (ir *SelectColumnResolvable[T]) IPAddressWithPort() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.IPAddressWithPort())
	return ir
}

// IPAddressWithPortFn runs IPAddressWithPort only when the callback returns true.
func (ir *SelectColumnResolvable[T]) IPAddressWithPortFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("IPAddressWithPortFn", fn), rules.IPAddressWithPort()))
	return ir
}

// JSON fails if any non-empty value is not valid JSON.
func (ir *SelectColumnResolvable[T]) JSON() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.JSON())
	return ir
}

// JSONFn runs JSON only when the callback returns true.
func (ir *SelectColumnResolvable[T]) JSONFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("JSONFn", fn), rules.JSON()))
	return ir
}

// Lowercase fails if any value is not entirely lowercase.
func (ir *SelectColumnResolvable[T]) Lowercase() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Lowercase())
	return ir
}

// LowercaseFn runs Lowercase only when the callback returns true.
func (ir *SelectColumnResolvable[T]) LowercaseFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("LowercaseFn", fn), rules.Lowercase()))
	return ir
}

// NotRegex fails if any non-empty value matches the supplied regular expression: the reverse of Regex.
func (ir *SelectColumnResolvable[T]) NotRegex(pattern string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.NotRegex(pattern))
	return ir
}

// NotRegexFn is the dynamic variant of NotRegex; resolves the pattern per request.
func (ir *SelectColumnResolvable[T]) NotRegexFn(fn func(ctx *ctxform.Field[T]) (pattern string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.NotRegexFn(field.AdaptRuleArgs2[T, string]("NotRegexFn", fn)))
	return ir
}

// Regex fails if any non-empty value does not match the supplied regular expression.
// Use anchors when the entire value must match, such as ^[A-Za-z-]+$.
func (ir *SelectColumnResolvable[T]) Regex(pattern string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Regex(pattern))
	return ir
}

// RegexFn is the dynamic variant of Regex; resolves the pattern per request.
func (ir *SelectColumnResolvable[T]) RegexFn(fn func(ctx *ctxform.Field[T]) (pattern string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.RegexFn(field.AdaptRuleArgs2[T, string]("RegexFn", fn)))
	return ir
}

// StartsWith fails if any non-empty value does not begin with at least one of the given prefixes.
func (ir *SelectColumnResolvable[T]) StartsWith(prefixes ...string) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.StartsWith(prefixes...))
	return ir
}

// StartsWithFn is the dynamic variant of StartsWith; resolves the prefix set per request.
func (ir *SelectColumnResolvable[T]) StartsWithFn(fn func(ctx *ctxform.Field[T]) (prefixes []string, run bool, err error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.StartsWithFn(field.AdaptRuleArgs2[T, []string]("StartsWithFn", fn)))
	return ir
}

// Uppercase fails if any value is not entirely uppercase.
func (ir *SelectColumnResolvable[T]) Uppercase() *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Uppercase())
	return ir
}

// UppercaseFn runs Uppercase only when the callback returns true.
func (ir *SelectColumnResolvable[T]) UppercaseFn(fn func(ctx *ctxform.Field[T]) (bool, error)) *SelectColumnResolvable[T] {
	ir.SelectField.ValidationRulesArr = append(ir.SelectField.ValidationRulesArr, rules.Conditional(field.AdaptRuleCtx[T, bool]("UppercaseFn", fn), rules.Uppercase()))
	return ir
}

// END GENERATED METHODS
