package attributes

func LiveToggleFieldAttributes(route string) map[string]any {
	return map[string]any{
		"hx-post":    route,
		"hx-trigger": "change",
		"hx-target":  "form",
		"hx-swap":    "outerHTML",
	}
}
