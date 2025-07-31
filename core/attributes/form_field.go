package attributes

func LiveFieldAttributes(route string, debounceMs string) map[string]any {
	return map[string]any{
		"hx-post":    route,
		"hx-trigger": "input changed delay:" + debounceMs + "ms",
		"hx-target":  "form",
		"hx-swap":    "outerHTML",
	}
}
