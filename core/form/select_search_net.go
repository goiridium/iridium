package form

import (
	"fmt"
	"net/http"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/helpers"
)

// remoteSearcher is a field that answers a remote search, such as a select
// that searches remotely.
type remoteSearcher interface {
	ServeRemoteSearch(w http.ResponseWriter, r *http.Request) error
}

// RunSelectSearchCallback answers the remote search of the field the request
// names in its field query value. Like an upload, the request carries the
// form's checkpoint; the field must be in it and be visible, enabled and
// editable for this request, so a select hidden from a user never searches
// for them.
func RunSelectSearchCallback[T core.Model](v *FormResolvable[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r = callbackerr.Request(r)
		ctx, err := newFormSubmitContext(w, r, v, false)
		if err != nil {
			writeFormError(r, w, err)
			return
		}
		runSelectSearch(w, r, ctxform.Erase(ctx), handleOf(v))
	}
}

func runSelectSearch(w http.ResponseWriter, r *http.Request, ctx *ctxform.Erased, v *formHandle) {
	control := r.URL.Query().Get("field")
	data, err := helpers.GetFormData(ctx.Base.Request)
	if err != nil {
		writeFormError(r, w, err)
		return
	}
	restoredState, err := openFormState(ctx, v, data.StateToken, checkpointFEID(ctx, v))
	if err != nil {
		writeFormError(r, w, err)
		return
	}
	ctx.SetState(restoredState)
	if _, err := resolveRestoredFEID(ctx, v, restoredState); err != nil {
		writeFormError(r, w, err)
		return
	}
	if err := v.loadRequestRecord(ctx, w, r); err != nil {
		report.Failed(r, "select search's record lookup", err)
		http.Error(w, i18n.T(r.Context(), coreNet.ErrorTranslationKey(err)), coreNet.ErrorStatus(err))
		return
	}

	formDefinition := resolveFormDefinitionReadOnly(ctx, v)
	if err := validateCurrentStateSchema(formDefinition, ctx, restoredState); err != nil {
		writeFormError(r, w, err)
		return
	}
	fieldPath, ok := statePathForControl(restoredState, control)
	if !ok || !contractContainsPath(restoredState, fieldPath) {
		writeFormError(r, w, formstate.NewFailure(formstate.FailureInvalid))
		return
	}

	lifecycleManager := newFormLifecycle(
		formDefinition, ctx, options.NewCustomFieldValidation(fieldPath), restoredState,
	)
	fieldNode := lifecycleManager.FlatForm[fieldPath]
	if fieldNode == nil {
		fieldNode = lifecycleManager.FlatForm[control]
	}
	if fieldNode == nil || fieldNode.ResolvableField == nil {
		writeFormError(r, w, formstate.NewFailure(formstate.FailureInvalid))
		return
	}
	resolvedFields := lifecycleManager.resolveFormReadOnly()
	// A callback that failed while the form resolved (a field's HiddenFn,
	// say) left a zero value: nothing is decided from it.
	if err := callbackerr.Err(r.Context()); err != nil {
		failFormCallback(r, w, "select search resolve", err)
		return
	}
	if formDefinition.DisabledBool ||
		effectiveFieldHidden(lifecycleManager, fieldNode, resolvedFields) ||
		effectiveFieldDisabled(lifecycleManager, fieldNode, resolvedFields) ||
		effectiveFieldReadOnly(lifecycleManager, fieldNode, resolvedFields) {
		http.Error(w, i18n.T(ctx.Typed, "errors.forbidden"), http.StatusForbidden)
		return
	}
	searcher, ok := fieldNode.ResolvableField.Typed().(remoteSearcher)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := searcher.ServeRemoteSearch(w, r); err != nil {
		if failed := callbackerr.Err(r.Context()); failed != nil {
			failFormCallback(r, w, fmt.Sprintf("select %q's remote search", control), failed)
			return
		}
		report.Failed(r, fmt.Sprintf("select %q's remote search", control), err)
		http.Error(w, i18n.T(ctx.Typed, coreNet.ErrorTranslationKey(err)), coreNet.ErrorStatus(err))
	}
}
