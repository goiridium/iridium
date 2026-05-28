package attributes

func BulkActionAttributes(postPath string, panelPath string) map[string]any {
	if postPath == "" {
		return map[string]any{}
	}
	return map[string]any{
		// :hx-post is alpine controlled. We include the table's current url state in the post request
		// so we can allow users to access the table request in actions to do neat things.
		":hx-post":    "wrapServerQueryString(\"" + panelPath + postPath + "\")",
		"hx-trigger":  "click",
		"hx-push-url": "false",
		"hx-swap":     "none",
		":hx-vals":    "getSelectedRowsJSON()",
		":disabled":   "!hasSelectedRows",
		"@click.stop": "",
	}
}
