package attributes

import "strconv"

func LiveToggleFieldAttributes(route string) map[string]any {
	return map[string]any{
		"hx-post":    route,
		"hx-trigger": "change",
		"hx-ext":     "alpine-morph",
		"hx-target":  "closest form",
		"hx-swap":    "morph",
	}
}

func LiveFieldAttributes(route string, debounceMs uint) map[string]any {
	trigger := "input changed"
	if debounceMs > 0 {
		trigger += " delay:" + strconv.FormatUint(uint64(debounceMs), 10) + "ms"
	}
	return map[string]any{
		"hx-post":    route,
		"hx-trigger": trigger,
		"hx-ext":     "alpine-morph",
		"hx-target":  "closest form",
		"hx-swap":    "morph",
	}
}

func LiveButtonAttributes(route string) map[string]any {
	return map[string]any{
		"hx-post":    route,
		"hx-trigger": "click",
		"hx-ext":     "alpine-morph",
		"hx-target":  "closest form",
		"hx-swap":    "morph",
	}
}
