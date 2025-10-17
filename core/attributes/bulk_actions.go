package attributes

func BulkActionAttributes(postPath string) map[string]any {
	return map[string]any{
		"hx-post":     "/admin/whatever",
		"hx-target":   "#table-content",
		"hx-trigger":  "click",
		"hx-swap":     "innerHTML",
		":hx-vals":    "getSelectedRowsJSON()",
		":disabled":   "!hasSelectedRows",
		"@click.stop": "",
	}
}
