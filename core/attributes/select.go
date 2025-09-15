package attributes

func LiveSectionFieldAttributes(route string, debounceMs string) map[string]any {
	if debounceMs == "" {
		debounceMs = "500"
	}
	return map[string]any{
		"hx-post":    route,
		"hx-trigger": "change",
		"hx-target":  "form",
		"hx-swap":    "outerHTML",
	}
}
