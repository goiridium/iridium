package attributes

func ActionLinkAttributes(slug string, panelPath string) map[string]any {
	var attributes map[string]any
	attributes = map[string]any{
		"href": panelPath + slug,
	}
	return attributes
}
