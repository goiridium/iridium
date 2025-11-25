package attributes

func LiveFieldAttributes(route string, debounceMs string) map[string]any {
	if debounceMs == "" {
		debounceMs = "500"
	}
	return map[string]any{
		"hx-post":    route,
		"hx-trigger": "input changed delay:" + debounceMs + "ms",
		"hx-ext":     "alpine-morph",
		"hx-target":  "form",
		"hx-swap":    "morph",
	}
}
