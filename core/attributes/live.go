package attributes

import "strconv"

// Live requests deliberately carry no hx-sync. The browser form state
// coordinator serializes every request for a form, so each one is built from
// the latest checkpoint token; HTMX's own queues would send a stale body.
func LiveToggleFieldAttributes(route, field string) map[string]any {
	// Discrete controls are locked by the browser live-request coordinator
	// until their response has settled, which also stops a double click from
	// repeating a live action.
	return map[string]any{
		"data-iridium-live-field":  field,
		"data-iridium-live-policy": "lock",
		"hx-post":                  route,
		"hx-trigger":               "change",
		"hx-target":                "closest form",
		"hx-swap":                  "outerMorph",
	}
}

func LiveFieldAttributes(route, field string, debounceMs uint, onBlur bool) map[string]any {
	// Text input is different from a toggle: it stays editable, and the form
	// state coordinator sends the newest value once the current request ends.
	// On blur it is sent once, when the user leaves a field they changed.
	trigger := "input changed"
	if onBlur {
		trigger = "change"
	} else if debounceMs > 0 {
		trigger += " delay:" + strconv.FormatUint(uint64(debounceMs), 10) + "ms"
	}
	return map[string]any{
		"data-iridium-live-field":  field,
		"data-iridium-live-policy": "replace",
		"hx-post":                  route,
		"hx-trigger":               trigger,
		"hx-target":                "closest form",
		"hx-swap":                  "outerMorph",
	}
}

func LiveButtonAttributes(route, field string) map[string]any {
	return map[string]any{
		"data-iridium-live-field":  field,
		"data-iridium-live-policy": "lock",
		"hx-post":                  route,
		"hx-trigger":               "click",
		"hx-target":                "closest form",
		"hx-swap":                  "outerMorph",
	}
}
