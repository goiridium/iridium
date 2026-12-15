package form

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
)

// definitionOptions are a form's settings. They are keyed by the form's
// context type FS, *ctxform.FormSubmit[T]: FS is a pointer, so Go compiles
// the code that copies and resolves them once for every model.
type definitionOptions[FS ctxbase.CustomContext] struct {
	GridColumnsMap                     tools.Resolvable[FS, map[string]int]
	DisabledBool                       tools.Resolvable[FS, bool]
	CardBool                           tools.Resolvable[FS, bool]
	HideFooterBool                     tools.Resolvable[FS, bool]
	ReloadAfterSubmitBool              tools.Resolvable[FS, bool]
	ReloadModalParentBool              tools.Resolvable[FS, bool]
	RerenderAfterSubmitBool            tools.Resolvable[FS, bool]
	WarnOnRecordChangeBool             bool
	HasExplicitFEIDBool                bool
	SuccessNotificationObj             *notification.Notification
	SuccessNotificationDisabled        bool
	RequiresConfirmationBool           tools.Resolvable[FS, bool]
	ConfirmationTitleStr               tools.Resolvable[FS, string]
	ConfirmationMessageStr             tools.Resolvable[FS, string]
	SubmitLabelStr                     tools.Resolvable[FS, string]
	SubmitTooltipStr                   tools.Resolvable[FS, string]
	SubmitButtonResolverFn             func(ctx FS) (templ.Component, error)
	WarnOnUnsavedChangesBool           bool
	WarnOnUnsavedChangesConfiguredBool bool
	actionsDisabled                    bool
	StateSchemaVersionInt              uint16
	DormantStatePathsArr               []string
}

func newDefinitionOptions[FS ctxbase.CustomContext]() definitionOptions[FS] {
	return definitionOptions[FS]{
		HideFooterBool:          tools.Resolvable[FS, bool]{IsStatic: true, StaticValue: false},
		ReloadAfterSubmitBool:   tools.Resolvable[FS, bool]{IsStatic: true, StaticValue: true},
		ReloadModalParentBool:   tools.Resolvable[FS, bool]{IsStatic: true, StaticValue: false},
		RerenderAfterSubmitBool: tools.Resolvable[FS, bool]{IsStatic: true, StaticValue: false},
	}
}

// copyDefinitionOptions returns o for a copy of its form, with its own
// notification and dormant paths.
func copyDefinitionOptions[FS ctxbase.CustomContext](o *definitionOptions[FS]) definitionOptions[FS] {
	copied := *o
	copied.SuccessNotificationObj = o.SuccessNotificationObj.Copy()
	copied.DormantStatePathsArr = append([]string(nil), o.DormantStatePathsArr...)
	return copied
}

// warnOnUnsavedChangesEnabled is the form's own setting, or else the
// WarnOnUnsavedChanges of the app ctx's request belongs to.
func warnOnUnsavedChangesEnabled[FS ctxbase.CustomContext](ctx FS, o *definitionOptions[FS]) bool {
	if o.WarnOnUnsavedChangesConfiguredBool {
		return o.WarnOnUnsavedChangesBool
	}
	return ctxbase.ConfigFor(ctx).WarnOnUnsavedChanges
}

// resolveDefinitionSettings resolves a form's settings for a request.
func resolveDefinitionSettings[FS ctxbase.CustomContext](ctx FS, o *definitionOptions[FS], actionable *traits.Actionable, operation string) FormDefinitionSettings {
	requiresConfirmation := o.RequiresConfirmationBool.GetStatic()
	confirmationTitle := o.ConfirmationTitleStr.GetStatic()
	confirmationMessage := o.ConfirmationMessageStr.GetStatic()
	if requiresConfirmation {
		if confirmationTitle == "" {
			confirmationTitle = i18n.T(ctx, defaultConfirmationTitleKey)
		}
		if confirmationMessage == "" {
			confirmationMessage = i18n.T(ctx, defaultConfirmationMessageKey)
		}
	}
	var submitButtonComponent templ.Component
	if o.SubmitButtonResolverFn != nil && !tools.CallbackSkipped(ctx) {
		button, err := o.SubmitButtonResolverFn(ctx)
		if err != nil {
			_ = tools.CallbackFailed(ctx, "SubmitButtonFn", err)
		} else {
			submitButtonComponent = button
		}
	}
	stateSchemaVersion := o.StateSchemaVersionInt
	if stateSchemaVersion == 0 {
		stateSchemaVersion = 1
	}
	return FormDefinitionSettings{
		Actionable:                  actionable,
		OperationStr:                operation,
		GridColumnsMap:              o.GridColumnsMap.Get(ctx),
		DisabledBool:                o.DisabledBool.Get(ctx),
		CardBool:                    o.CardBool.Get(ctx),
		HideFooterBool:              o.HideFooterBool.Get(ctx),
		ReloadAfterSubmitBool:       o.ReloadAfterSubmitBool.Get(ctx),
		WarnOnRecordChangeBool:      o.WarnOnRecordChangeBool,
		SuccessNotificationObj:      o.SuccessNotificationObj,
		SuccessNotificationDisabled: o.SuccessNotificationDisabled,
		RequiresConfirmationBool:    requiresConfirmation,
		ConfirmationTitleStr:        confirmationTitle,
		ConfirmationMessageStr:      confirmationMessage,
		SubmitLabelStr:              o.SubmitLabelStr.Get(ctx),
		SubmitTooltipStr:            o.SubmitTooltipStr.Get(ctx),
		SubmitButtonComponent:       submitButtonComponent,
		WarnOnUnsavedChangesBool:    warnOnUnsavedChangesEnabled(ctx, o),
		StateSchemaVersion:          stateSchemaVersion,
		DormantStatePaths:           append([]string(nil), o.DormantStatePathsArr...),
		ReloadModalParentBool:       o.ReloadModalParentBool.Get(ctx),
		RerenderAfterSubmitBool:     o.RerenderAfterSubmitBool.Get(ctx),
	}
}
