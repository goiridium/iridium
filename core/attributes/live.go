package attributes

import "strconv"

func LiveToggleFieldAttributes(route, field string) map[string]any {
	// Discrete controls cannot safely accept another edit while the response
	// morphs their form. Drop the extra request and let the browser coordinator
	// hold the control until the server response has settled.
	return map[string]any{
		"data-iridium-live-field":  field,
		"data-iridium-live-policy": "lock",
		"hx-post":                  route,
		"hx-sync":                  "this:drop",
		"hx-trigger":               "change",
		"hx-target":                "closest form",
		"hx-swap":                  "outerMorph",
	}
}

func LiveFieldAttributes(route, field string, debounceMs uint) map[string]any {
	// Text input is different from a toggle: the newest debounced value replaces
	// an older request instead of blocking the user from continuing to type.
	trigger := "input changed"
	if debounceMs > 0 {
		trigger += " delay:" + strconv.FormatUint(uint64(debounceMs), 10) + "ms"
	}
	return map[string]any{
		"data-iridium-live-field":  field,
		"data-iridium-live-policy": "replace",
		"hx-post":                  route,
		"hx-sync":                  "this:replace",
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
		"hx-sync":                  "this:drop",
		"hx-trigger":               "click",
		"hx-target":                "closest form",
		"hx-swap":                  "outerMorph",
	}
}
