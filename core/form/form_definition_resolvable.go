package form

import (
	"maps"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	traits2 "github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/fieldUtil"
	"github.com/iridiumgo/iridium/core/iridium/id"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/tools"
	routes2 "github.com/iridiumgo/iridium/network/routes"
)

type FormDefinitionResolvable[T core.Model] struct {
	*traits2.Actionable
	*id.FEIDable
	OperationStr                       tools.Resolvable[*context.Context, string]
	FieldsArr                          tools.Resolvable[*ctxForm.FormSubmit[T], []field.IFormFieldResolvable[T]]
	FieldsMap                          tools.Resolvable[*ctxForm.FormSubmit[T], map[string]field.IFormFieldResolvable[T]]
	schemaFields                       []field.IFormFieldResolvable[T]
	FieldRelationships                 map[string]any
	FieldArrResolutionMutations        []func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T]
	GridColumnsMap                     tools.Resolvable[*ctxForm.FormSubmit[T], map[string]int]
	FormHooksArr                       *FormLifecycleHooks[T]
	ModelDriver                        driver.Resolvable[*ctxDriver.Resolve, T]
	DisabledBool                       tools.Resolvable[*ctxForm.FormSubmit[T], bool]
	CardBool                           tools.Resolvable[*ctxForm.FormSubmit[T], bool]
	HideFooterBool                     tools.Resolvable[*ctxForm.FormSubmit[T], bool]
	ReloadAfterSubmitBool              tools.Resolvable[*ctxForm.FormSubmit[T], bool]
	ReloadModalParentBool              tools.Resolvable[*ctxForm.FormSubmit[T], bool]
	RerenderAfterSubmitBool            tools.Resolvable[*ctxForm.FormSubmit[T], bool]
	WarnOnRecordChangeBool             bool
	HasExplicitFEIDBool                bool
	SuccessNotificationObj             *notification.Notification
	SuccessNotificationDisabled        bool
	RequiresConfirmationBool           tools.Resolvable[*ctxForm.FormSubmit[T], bool]
	ConfirmationTitleStr               tools.Resolvable[*ctxForm.FormSubmit[T], string]
	ConfirmationMessageStr             tools.Resolvable[*ctxForm.FormSubmit[T], string]
	SubmitLabelStr                     tools.Resolvable[*ctxForm.FormSubmit[T], string]
	SubmitTooltipStr                   tools.Resolvable[*ctxForm.FormSubmit[T], string]
	SubmitButtonResolverFn             func(ctx *ctxForm.FormSubmit[T]) templ.Component
	WarnOnUnsavedChangesBool           bool
	WarnOnUnsavedChangesConfiguredBool bool
	actionsDisabled                    bool
	StateSchemaVersionInt              uint16
	DormantStatePathsArr               []string
}

const (
	defaultConfirmationTitleKey   = "ui.confirm.title"
	defaultConfirmationMessageKey = "ui.confirm.message"
	confirmationFieldName         = "_iridium_confirmation"
	confirmationFieldValue        = "confirmed"
	confirmationEventName         = "iridium:form-confirmation"
)

func NewForm[T core.Model](d driver.IDriver[T]) *FormDefinitionResolvable[T] {
	RegisterFormResolver[T]()
	resolvableDriver := driver.Static[*ctxDriver.Resolve, T](d)
	return &FormDefinitionResolvable[T]{
		FEIDable:                    id.NewFEIDable(),
		FieldsArr:                   tools.Resolvable[*ctxForm.FormSubmit[T], []field.IFormFieldResolvable[T]]{IsStatic: true, StaticValue: []field.IFormFieldResolvable[T]{}},
		FieldsMap:                   tools.Resolvable[*ctxForm.FormSubmit[T], map[string]field.IFormFieldResolvable[T]]{IsStatic: true, StaticValue: map[string]field.IFormFieldResolvable[T]{}},
		FieldArrResolutionMutations: make([]func(resolvable field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T], 0),
		FieldRelationships:          make(map[string]any),
		Actionable:                  traits2.NewActionable(),
		FormHooksArr:                NewFormLifecycleHooks[T](),
		ModelDriver:                 resolvableDriver,
		HideFooterBool:              tools.Resolvable[*ctxForm.FormSubmit[T], bool]{IsStatic: true, StaticValue: false},
		ReloadAfterSubmitBool:       tools.Resolvable[*ctxForm.FormSubmit[T], bool]{IsStatic: true, StaticValue: true},
		ReloadModalParentBool:       tools.Resolvable[*ctxForm.FormSubmit[T], bool]{IsStatic: true, StaticValue: false},
		RerenderAfterSubmitBool:     tools.Resolvable[*ctxForm.FormSubmit[T], bool]{IsStatic: true, StaticValue: false},
	}
}

// Schema declares the fields rendered by the form, in order.
// You need to supply a list of different form fields and layouts here
// to construct your form's definition.
func (fd *FormDefinitionResolvable[T]) Schema(fields ...field.IFormFieldResolvable[T]) *FormDefinitionResolvable[T] {
	fd.schemaFields = make([]field.IFormFieldResolvable[T], len(fields))
	copy(fd.schemaFields, fields)
	fd.setSchemaResolvers()

	// Schema replaces the field graph, so rebuild all derived metadata as well.
	// Keeping the old action and relationship entries here made repeated Schema
	// calls silently retain routes and relationships from the previous schema.
	fd.Actionable = traits2.NewActionable()
	fd.FieldRelationships = make(map[string]any)

	// Add in all sub actions - may need to be moved if field duplication via repeater introduces new fields! TODO
	if !fd.actionsDisabled {
		for _, f := range fields {
			fd.Actionable.PrefixedSubActionable(routes2.FormActions, f.GetActionable())
		}
	}
	for _, f := range fields {
		maps.Copy(fd.FieldRelationships, f.GetFieldRelationship())
	}
	return fd
}

// StateSchemaVersion identifies the application schema that owns the draft
// contract. Increment it when a deployment makes an incompatible state
// change, such as removing a retained field or changing its codec.
func (fd *FormDefinitionResolvable[T]) StateSchemaVersion(version uint16) *FormDefinitionResolvable[T] {
	if version == 0 {
		version = 1
	}
	fd.StateSchemaVersionInt = version
	return fd
}

// RetainDormantState declares fields that may be temporarily absent from a
// dynamic branch while their draft remains recoverable. The fields stay
// non-writable until the branch is rendered again.
func (fd *FormDefinitionResolvable[T]) RetainDormantState(paths ...string) *FormDefinitionResolvable[T] {
	fd.DormantStatePathsArr = append(fd.DormantStatePathsArr, paths...)
	return fd
}

// setSchemaResolvers keeps the registered schema immutable. Each resolver gets
// a fresh field graph so request-scoped mutations cannot leak into later
// renders or concurrent requests.
func (fd *FormDefinitionResolvable[T]) setSchemaResolvers() {
	tools.SetFieldValue(&fd.FieldsArr, func(ctx *ctxForm.FormSubmit[T]) []field.IFormFieldResolvable[T] {
		return fd.resolveFields(ctx)
	})
	tools.SetFieldValue(&fd.FieldsMap, func(ctx *ctxForm.FormSubmit[T]) map[string]field.IFormFieldResolvable[T] {
		return fd.resolveFieldMap(ctx, fd.resolveFields(ctx))
	})
}

func (fd *FormDefinitionResolvable[T]) resolveFields(ctx *ctxForm.FormSubmit[T]) []field.IFormFieldResolvable[T] {
	fields := make([]field.IFormFieldResolvable[T], len(fd.schemaFields))
	for i, base := range fd.schemaFields {
		resolved := base.Copy()
		for _, mutation := range fd.FieldArrResolutionMutations {
			resolved = mutation(resolved)
		}
		// This is definition state, not a schema mutation. Applying it at the
		// end keeps it from being appended once per Schema call and ensures every
		// request-scoped field receives the current driver configuration.
		resolved.SetModelDriver(fd.ModelDriver)
		fields[i] = resolved
	}
	return fields
}

func (fd *FormDefinitionResolvable[T]) resolveFieldMap(ctx *ctxForm.FormSubmit[T], fields []field.IFormFieldResolvable[T]) map[string]field.IFormFieldResolvable[T] {
	fieldMap := make(map[string]field.IFormFieldResolvable[T], len(fields))
	for _, f := range fields {
		// Key on the form identifier (data path for leaf fields and tree path
		// for presentational layouts) so live-update lookups from the browser
		// hit directly and presentational layouts don't collide with ancestors.
		fieldMap[field.FormIdentifierFor(f)] = f
		if layout, ok := f.(field.IFormFieldLayoutResolvable[T]); ok {
			fieldMap = tools.MergeMaps(fieldMap, layout.GetFieldMap(ctx))
		}
	}
	return fieldMap
}

func (fd *FormDefinitionResolvable[T]) resolveFieldsAndMap(ctx *ctxForm.FormSubmit[T]) ([]field.IFormFieldResolvable[T], map[string]field.IFormFieldResolvable[T]) {
	if fd.schemaFields == nil {
		return fd.FieldsArr.Get(ctx), fd.FieldsMap.Get(ctx)
	}
	fields := fd.resolveFields(ctx)
	return fields, fd.resolveFieldMap(ctx, fields)
}

// SchemaColumns sets a per-breakpoint grid column count for the form.  Keys are
// breakpoint names ("xs", "sm", "md", "lg", "xl", "2xl"; any other key is
// ignored) and values are the number of columns the form's grid should expose
// from that breakpoint up, until a larger breakpoint sets another.
// Individual fields opt into multi-column spans via .ColumnSpan(n) /
// .ColumnSpanFull() — without that, every field renders one-per-row.
//
// Use SchemaColumnsFixed when the breakpoint distinction doesn't matter.
func (fd *FormDefinitionResolvable[T]) SchemaColumns(columns map[string]int) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.GridColumnsMap, columns)
	return fd
}

// SchemaColumnsFn is the deferred variant of SchemaColumns.
func (fd *FormDefinitionResolvable[T]) SchemaColumnsFn(fn func(ctx *ctxForm.FormSubmit[T]) map[string]int) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.GridColumnsMap, fn)
	return fd
}

// SchemaColumnsFixed is a shorthand for "the same column count at every
// breakpoint".  Equivalent to SchemaColumns(map[string]int{"xs": column}) —
// handy when responsive layout isn't a concern.
func (fd *FormDefinitionResolvable[T]) SchemaColumnsFixed(column int) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.GridColumnsMap, func(ctx *ctxForm.FormSubmit[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(column)
	})
	return fd
}

// SchemaColumnsFixedFn is the deferred variant of SchemaColumnsFixed — the column
// count is produced per-request rather than fixed at build time.
func (fd *FormDefinitionResolvable[T]) SchemaColumnsFixedFn(fn func(ctx *ctxForm.FormSubmit[T]) int) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.GridColumnsMap, func(ctx *ctxForm.FormSubmit[T]) map[string]int {
		return fieldUtil.ColumnSpanFixed(fn(ctx))
	})
	return fd
}

func (fd *FormDefinitionResolvable[T]) FEID(feID string) *FormDefinitionResolvable[T] {
	fd.FEIDable.SetFEID(feID)
	fd.HasExplicitFEIDBool = true
	return fd
}

// WarnOnRecordChange warns editors when this record is changed through another
// form or when a process broadcasts a matching single-record or mass record
// event. It is advisory and requires a stable FEID or FEID prefix so every
// producer addresses the same form definition.
// This is not a fool-proof concurrency lock. If a client misses a SSE notification
// indicating the record has changed, then they will never be warned.
func (fd *FormDefinitionResolvable[T]) WarnOnRecordChange() *FormDefinitionResolvable[T] {
	fd.WarnOnRecordChangeBool = true
	return fd
}

// WarnOnUnsavedChanges asks the browser to protect edits made in this form
// before navigation, unload, or modal close. Passing false explicitly opts the
// form out when the application-wide default is enabled.
func (fd *FormDefinitionResolvable[T]) WarnOnUnsavedChanges(enabled ...bool) *FormDefinitionResolvable[T] {
	on := true
	if len(enabled) > 0 {
		on = enabled[0]
	}
	fd.WarnOnUnsavedChangesBool = on
	fd.WarnOnUnsavedChangesConfiguredBool = true
	return fd
}

func (fd *FormDefinitionResolvable[T]) warnOnUnsavedChangesEnabled() bool {
	if fd.WarnOnUnsavedChangesConfiguredBool {
		return fd.WarnOnUnsavedChangesBool
	}
	return config.Config != nil && config.Config.WarnOnUnsavedChanges
}

// FEIDPrefix sets the form's front-end id to the given prefix plus a short
// random suffix (e.g. FEIDPrefix("events") -> "events-1a2b3c4d"). Use this when
// many forms should be refreshable or warned as a group through the matching
// SSE prefix APIs while still keeping unique DOM ids so they don't trip over
// each other — particularly when the same form is rendered multiple times
// (e.g. under the layout manager).
func (fd *FormDefinitionResolvable[T]) FEIDPrefix(prefix string) *FormDefinitionResolvable[T] {
	fd.FEIDable.SetFEIDPrefix(prefix)
	fd.HasExplicitFEIDBool = true
	return fd
}

// FEIDFn sets a per-request hook that computes the form's front-end id. Use it
// when one form definition is rendered as several independently-scoped
// instances. Returning "" falls back to the echoed "feid" param, a host context
// override, then the static FEID. See id.FEIDable.ResolveFEID for precedence.
func (fd *FormDefinitionResolvable[T]) FEIDFn(fn func(ctx *context.Context) string) *FormDefinitionResolvable[T] {
	fd.FEIDable.SetFEIDFn(fn)
	fd.HasExplicitFEIDBool = true
	return fd
}

// Operation allows you to set a simple string associated with this form that will later be passed back in your table's
// contexts. For example, you may set the operation of this form to "create" when passing it into your "create" page,
// so you can change your form's behaviour when the user is creating a record. As would go for "edit" for the "Edit" page.
// Setting the operation to "view" will disable all form fields automatically for you.
//
// Iridium's pre-generated pages already set "create", "edit", "view" as the operation where applicableble.
//
// You can set an operation directly on a form, or on the form page itself. Keep in mind, if you set this to a static
// value where you define your form, then all pages will receive forms with the same operation string. Generally, you
// want to set this where you pass a form into a page after creating a new form instance from your definition
// or on the form page itself, otherwise its essentially useless.
func (rt *FormDefinitionResolvable[T]) Operation(o string) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&rt.OperationStr, o)
	return rt
}

// OperationFn is a callback alias for Operation
func (rt *FormDefinitionResolvable[T]) OperationFn(fn func(ctx *context.Context) string) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&rt.OperationStr, fn)
	return rt
}

// Driver swaps the data driver this form reads/writes through.  Resources
// usually share one driver between table + form, but a form can override
// here.
func (fd *FormDefinitionResolvable[T]) Driver(dr driver.IDriver[T]) *FormDefinitionResolvable[T] {
	resolvableDriver := driver.Static[*ctxDriver.Resolve, T](dr)
	fd.ModelDriver = resolvableDriver
	return fd
}

// DriverFn is a callback alias for Driver
func (fd *FormDefinitionResolvable[T]) DriverFn(fn func(ctx *ctxDriver.Resolve) (driver.IDriver[T], error)) *FormDefinitionResolvable[T] {
	resolvableDriver := driver.Dynamic[*ctxDriver.Resolve, T](fn)
	fd.ModelDriver = resolvableDriver
	return fd
}

// Action runs after validation succeeds. Use ctx.FormModel to inspect the
// effective form state or ctx.Save to persist it through the configured driver.
func (fd *FormDefinitionResolvable[T]) Action(fn func(ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.Action = fn
	return fd
}

// FillModel supplies the persisted or initial model used to seed the first
// draft render. The form shows the model as it is, zeros included, whatever
// its operation: a stored 0 selects an option keyed "0". A field that should
// start empty (showing its DefaultValue, say) needs an empty value in the
// model, such as a nil pointer. Only a create form without FillModel skips
// zero values, since its model is the zero struct.
func (fd *FormDefinitionResolvable[T]) FillModel(fn func(ctx *ctxForm.FormSubmit[T]) (*T, error)) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.FillModel = fn
	return fd
}

func (fd *FormDefinitionResolvable[T]) GetModelDriver() driver.Resolvable[*ctxDriver.Resolve, T] {
	return fd.ModelDriver
}

// FillState registers a state-native draft initializer. It runs once during
// the initial form render and may use SetStateValue, ClearState, ResetState,
// or ReplaceState on the request context.
func (fd *FormDefinitionResolvable[T]) FillState(fn func(ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.FillState = fn
	return fd
}

// MutateStateBeforeFill registers a state-native mutation hook for the fill
// stage. The hook is evaluated before the resolved fields are rendered.
func (fd *FormDefinitionResolvable[T]) MutateStateBeforeFill(fn func(ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.MutateStateBeforeFill = fn
	return fd
}

// AfterFill runs once the form has been populated with its initial values
// and is about to be rendered.  Useful for last-mile decisions like
// disabling fields based on the loaded model, or emitting analytics.
func (fd *FormDefinitionResolvable[T]) AfterFill(fn func(ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.AfterFill = fn
	return fd
}

// MutateStateBeforeValidation registers a state-native mutation hook for the
// submit validation stage.
func (fd *FormDefinitionResolvable[T]) MutateStateBeforeValidation(fn func(ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.MutateStateBeforeValidation = fn
	return fd
}

// BeforeAction runs after validation has succeeded but before Action. Returning
// an error aborts the write.
func (fd *FormDefinitionResolvable[T]) BeforeAction(fn func(ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.BeforeAction = fn
	return fd
}

// AfterAction runs once the form's Action has succeeded. Returning an error
// here doesn't roll back the write because the action has already committed.
func (fd *FormDefinitionResolvable[T]) AfterAction(fn func(ctx *ctxForm.FormSubmit[T]) error) *FormDefinitionResolvable[T] {
	fd.FormHooksArr.AfterAction = fn
	return fd
}

// SuccessNotification overrides the application default notification for this
// form. It is sent after Action and AfterAction both complete successfully.
func (fd *FormDefinitionResolvable[T]) SuccessNotification(value *notification.Notification) *FormDefinitionResolvable[T] {
	fd.SuccessNotificationObj = value
	fd.SuccessNotificationDisabled = false
	return fd
}

// DisableSuccessNotification prevents this form from sending an automatic
// success notification. Notifications sent manually from hooks are unaffected.
func (fd *FormDefinitionResolvable[T]) DisableSuccessNotification() *FormDefinitionResolvable[T] {
	fd.SuccessNotificationDisabled = true
	return fd
}

// DisableReloadAfterSubmit keeps the submitted form response in place after a
// successful action. Redirects always take precedence over the default reload.
func (fd *FormDefinitionResolvable[T]) DisableReloadAfterSubmit() *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.ReloadAfterSubmitBool, false)
	return fd
}

// ReloadModalParentAfterSubmit reloads the page hosting a modal form after a
// successful action. This is useful when the modal edits a record page rather
// than a table that can be refreshed in place.
func (fd *FormDefinitionResolvable[T]) ReloadModalParentAfterSubmit() *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.ReloadModalParentBool, true)
	return fd
}

// RerenderAfterSubmit keeps the submitted form state in the response after a
// successful action instead of issuing a full-page reload. This is useful for
// server-rendered previews or summaries that are part of the form itself.
func (fd *FormDefinitionResolvable[T]) RerenderAfterSubmit() *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.RerenderAfterSubmitBool, true)
	return fd
}

// Disabled will set all fields to Disabled and prevent any actions associated with this form or any of it's components from being
// registered.
func (fd *FormDefinitionResolvable[T]) Disabled() *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.DisabledBool, true)
	fd.actionsDisabled = true
	fd.Actionable = traits2.NewActionable()
	return fd
}

// DisabledFn is the per-request variant of Disabled — same semantics, but
// the boolean is computed on each render so a form can be disabled for
// some users (e.g. read-only roles) and not others.
func (fd *FormDefinitionResolvable[T]) DisabledFn(disabled func(ctx *ctxForm.FormSubmit[T]) bool) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.DisabledBool, disabled)
	return fd
}

// Card places the form inside the standard bordered card surface.
func (fd *FormDefinitionResolvable[T]) Card() *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.CardBool, true)
	return fd
}

// CardFn is the per-request variant of Card.
func (fd *FormDefinitionResolvable[T]) CardFn(card func(ctx *ctxForm.FormSubmit[T]) bool) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.CardBool, card)
	return fd
}

// HideFooter suppresses the form's footer (submit button + any registered
// footer slots).  Useful for view-style pages where the form is rendered
// for display only — pair with Disabled() to make that intent explicit.
func (fd *FormDefinitionResolvable[T]) HideFooter() *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.HideFooterBool, true)
	return fd
}

// HideFooterFn is the per-request variant of HideFooter.
func (fd *FormDefinitionResolvable[T]) HideFooterFn(fn func(ctx *ctxForm.FormSubmit[T]) bool) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.HideFooterBool, fn)
	return fd
}

func (fd *FormDefinitionResolvable[T]) RequiresConfirmation() *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.RequiresConfirmationBool, true)
	return fd
}
func (fd *FormDefinitionResolvable[T]) RequiresConfirmationFn(fn func(ctx *ctxForm.FormSubmit[T]) bool) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.RequiresConfirmationBool, fn)
	return fd
}
func (fd *FormDefinitionResolvable[T]) ConfirmationMessage(msg string) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.ConfirmationMessageStr, msg)
	return fd
}
func (fd *FormDefinitionResolvable[T]) ConfirmationMessageFn(fn func(ctx *ctxForm.FormSubmit[T]) string) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.ConfirmationMessageStr, fn)
	return fd
}
func (fd *FormDefinitionResolvable[T]) ConfirmationTitle(title string) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.ConfirmationTitleStr, title)
	return fd
}
func (fd *FormDefinitionResolvable[T]) ConfirmationTitleFn(fn func(ctx *ctxForm.FormSubmit[T]) string) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.ConfirmationTitleStr, fn)
	return fd
}

// SubmitLabel customizes the text on the form's submit button. Empty string
// falls back to the default ("Submit").
func (fd *FormDefinitionResolvable[T]) SubmitLabel(label string) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.SubmitLabelStr, label)
	return fd
}

// SubmitLabelFn is the per-request variant of SubmitLabel — the label is
// computed on each render instead of fixed at build time.
func (fd *FormDefinitionResolvable[T]) SubmitLabelFn(fn func(ctx *ctxForm.FormSubmit[T]) string) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.SubmitLabelStr, fn)
	return fd
}

// SubmitTooltip adds supporting text to the submit button on hover or focus.
func (fd *FormDefinitionResolvable[T]) SubmitTooltip(tooltip string) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.SubmitTooltipStr, tooltip)
	return fd
}

// SubmitTooltipFn is the per-request variant of SubmitTooltip.
func (fd *FormDefinitionResolvable[T]) SubmitTooltipFn(fn func(ctx *ctxForm.FormSubmit[T]) string) *FormDefinitionResolvable[T] {
	tools.SetFieldValue(&fd.SubmitTooltipStr, fn)
	return fd
}

// SubmitButton replaces the default submit button with an arbitrary
// component. The callback is invoked on each render (fill, live, and action
// validation re-renders) and the returned component is rendered in place of the
// default label + loader button. The caller owns the markup and must render a
// type="submit" control; tooltip wrapping is not applied.
func (fd *FormDefinitionResolvable[T]) SubmitButton(fn func(ctx *ctxForm.FormSubmit[T]) templ.Component) *FormDefinitionResolvable[T] {
	fd.SubmitButtonResolverFn = fn
	return fd
}

// Copy
func (fd *FormDefinitionResolvable[T]) Copy() *FormDefinitionResolvable[T] {
	schemaFields := make([]field.IFormFieldResolvable[T], len(fd.schemaFields))
	for i, schemaField := range fd.schemaFields {
		schemaFields[i] = schemaField.Copy()
	}

	var feIDable *id.FEIDable
	if fd.FEIDable != nil {
		feIDableValue := *fd.FEIDable
		feIDable = &feIDableValue
	}

	var formHooks *FormLifecycleHooks[T]
	if fd.FormHooksArr != nil {
		formHooksValue := *fd.FormHooksArr
		formHooks = &formHooksValue
	}

	fieldRelationships := make(map[string]any, len(fd.FieldRelationships))
	maps.Copy(fieldRelationships, fd.FieldRelationships)
	actionable := traits2.NewActionable()
	if fd.Actionable != nil {
		actionable = fd.Actionable.DeepCopy()
	}
	copied := &FormDefinitionResolvable[T]{
		OperationStr:                       fd.OperationStr,
		FEIDable:                           feIDable,
		Actionable:                         actionable,
		DisabledBool:                       fd.DisabledBool,
		CardBool:                           fd.CardBool,
		FieldsArr:                          fd.FieldsArr,
		FieldsMap:                          fd.FieldsMap,
		schemaFields:                       schemaFields,
		FieldRelationships:                 fieldRelationships,
		FieldArrResolutionMutations:        append([]func(field.IFormFieldResolvable[T]) field.IFormFieldResolvable[T](nil), fd.FieldArrResolutionMutations...),
		FormHooksArr:                       formHooks,
		GridColumnsMap:                     fd.GridColumnsMap,
		ModelDriver:                        fd.ModelDriver,
		HideFooterBool:                     fd.HideFooterBool,
		ReloadAfterSubmitBool:              fd.ReloadAfterSubmitBool,
		ReloadModalParentBool:              fd.ReloadModalParentBool,
		RerenderAfterSubmitBool:            fd.RerenderAfterSubmitBool,
		WarnOnRecordChangeBool:             fd.WarnOnRecordChangeBool,
		HasExplicitFEIDBool:                fd.HasExplicitFEIDBool,
		SuccessNotificationObj:             fd.SuccessNotificationObj.Copy(),
		SuccessNotificationDisabled:        fd.SuccessNotificationDisabled,
		RequiresConfirmationBool:           fd.RequiresConfirmationBool,
		ConfirmationMessageStr:             fd.ConfirmationMessageStr,
		ConfirmationTitleStr:               fd.ConfirmationTitleStr,
		SubmitLabelStr:                     fd.SubmitLabelStr,
		SubmitTooltipStr:                   fd.SubmitTooltipStr,
		SubmitButtonResolverFn:             fd.SubmitButtonResolverFn,
		WarnOnUnsavedChangesBool:           fd.WarnOnUnsavedChangesBool,
		WarnOnUnsavedChangesConfiguredBool: fd.WarnOnUnsavedChangesConfiguredBool,
		actionsDisabled:                    fd.actionsDisabled,
		StateSchemaVersionInt:              fd.StateSchemaVersionInt,
		DormantStatePathsArr:               append([]string(nil), fd.DormantStatePathsArr...),
	}
	if copied.schemaFields != nil {
		copied.setSchemaResolvers()
	}
	return copied
}

func (fd *FormDefinitionResolvable[T]) Resolve(ctx *ctxForm.FormSubmit[T]) *FormDefinitionConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*FormDefinitionResolvable[T], *FormDefinitionConcrete[T], *ctxForm.FormSubmit[T]](
		ctx, resolvers.FormDefinitionResolver, fd,
	)
}
