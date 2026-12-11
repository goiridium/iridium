package form

import (
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/field"
)

// FieldErrors are messages about a form's fields, keyed by each field's data
// path ("Title", or "Items[0].Name" in a repeater's first row), as a form's
// Validate hook returns them. A message whose path names no field of the form
// is shown as the form's own, in a danger notification.
type FieldErrors map[string][]string

// Add appends message to the messages of the field at path.
func (e FieldErrors) Add(path, message string) {
	e[path] = append(e[path], message)
}

func (e FieldErrors) Error() string {
	var b strings.Builder
	for _, path := range slices.Sorted(maps.Keys(e)) {
		for _, message := range e[path] {
			if b.Len() > 0 {
				b.WriteString("; ")
			}
			b.WriteString(path + ": " + message)
		}
	}
	return b.String()
}

// runValidateHook runs the form's Validate hook on a submit whose fields all
// passed. It reports stop when the submit ends there: with the hook's
// messages on their fields, or with its error.
func (flm *formLifecycle) runValidateHook(results *field.FormResolutionResult, touched collections.Set[string]) (*field.FormResolutionResult, error, bool) {
	err := flm.FormHooks.Validate(flm.FormCtx.Typed)
	if err == nil {
		if err := flm.checkHalt(); err != nil {
			return results, err, true
		}
		return nil, nil, false
	}
	var fieldErrs FieldErrors
	if !errors.As(err, &fieldErrs) {
		failed, err := actionFailure(results, err)
		return failed, err, true
	}
	var all, unowned []string
	for _, path := range slices.Sorted(maps.Keys(fieldErrs)) {
		owner, ok := flm.fieldForErrorPath(path)
		for _, message := range fieldErrs[path] {
			all = append(all, message)
			if !ok {
				unowned = append(unowned, message)
				continue
			}
			flm.addFieldFailure(owner, message)
		}
	}
	if len(all) == 0 {
		return nil, nil, false
	}
	failed := flm.resolveForm()
	failed.TouchedFields = touched
	if failed.AllValidationPassed {
		// No field shows its messages (hidden or locked fields aren't
		// validated): the form shows them all.
		unowned = all
	}
	if len(unowned) > 0 {
		return failed, flm.halt(strings.Join(unowned, " ")), true
	}
	return failed, nil, true
}

// fieldForErrorPath finds the field that shows a message about path: the
// field at that path, or else the nearest field holding it ("Items[0]" for a
// row's "Items[0].Missing", then "Items").
func (flm *formLifecycle) fieldForErrorPath(path string) (string, bool) {
	for path != "" {
		if node, ok := flm.FlatForm[path]; ok && node != nil {
			return path, true
		}
		if strings.HasSuffix(path, "]") {
			if open := strings.LastIndex(path, "["); open > 0 {
				path = path[:open]
				continue
			}
		}
		dot := strings.LastIndex(path, ".")
		if dot < 0 {
			break
		}
		path = path[:dot]
	}
	return "", false
}

// addFieldFailure adds message to the field at path once.
func (flm *formLifecycle) addFieldFailure(path, message string) {
	if slices.Contains(flm.fieldFailures[path], message) {
		return
	}
	flm.fieldFailures[path] = append(flm.fieldFailures[path], message)
}
