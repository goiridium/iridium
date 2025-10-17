package attributes

func BulkActionAttributes(postPath string, panelPath string) map[string]any {
	if postPath == "" {
		return map[string]any{}
	}
	return map[string]any{
		"hx-post":     panelPath + postPath,
		"hx-trigger":  "click",
		"hx-push-url": "false",
		"hx-swap":     "none",
		":hx-vals":    "getSelectedRowsJSON()",
		":disabled":   "!hasSelectedRows",
		"@click.stop": "",
	}
}
