package attributes

import "strconv"

func LiveFieldAttributes(route string, debounceMs uint) map[string]any {
	return map[string]any{
		"hx-post":    route,
		"hx-trigger": "input changed delay:" + strconv.FormatUint(uint64(debounceMs), 10) + "ms",
		"hx-ext":     "alpine-morph",
		"hx-target":  "form",
		"hx-swap":    "morph",
	}
}
