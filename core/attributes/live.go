package attributes

import "strconv"

func LiveToggleFieldAttributes(route, field string) map[string]any {
	return map[string]any{
		"data-iridium-live-field": field,
		"hx-post":                 route,
		"hx-trigger":              "change",
		"hx-target":               "closest form",
		"hx-swap":                 "outerMorph",
	}
}

func LiveFieldAttributes(route, field string, debounceMs uint) map[string]any {
	trigger := "input changed"
	if debounceMs > 0 {
		trigger += " delay:" + strconv.FormatUint(uint64(debounceMs), 10) + "ms"
	}
	return map[string]any{
		"data-iridium-live-field": field,
		"hx-post":                 route,
		"hx-trigger":              trigger,
		"hx-target":               "closest form",
		"hx-swap":                 "outerMorph",
	}
}

func LiveButtonAttributes(route, field string) map[string]any {
	return map[string]any{
		"data-iridium-live-field": field,
		"hx-post":                 route,
		"hx-trigger":              "click",
		"hx-target":               "closest form",
		"hx-swap":                 "outerMorph",
	}
}
