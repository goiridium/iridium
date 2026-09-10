package routes

const (
	DefaultRoutePrefixAdmin         string = "/admin"
	DefaultNamePrefixAdmin          string = "admin"
	DefaultHeaderActionsPrefix      string = "/header-actions/"
	DefaultTableRowActionsPrefix    string = "/table/actions/{id}/"
	DefaultTableRowClickAction      string = "/table/row/click/{id}/"
	DefaultTableHeaderActionsPrefix string = "/table/header-actions/"
	DefaultTableBulkActionPrefix    string = "/table/bulk-actions/"

	TableRowClick       = "row-click"
	TableRowDoubleClick = "row-double-click"

	DefaultMenuActionPrefix string = "/menu-actions/"

	FormFileUploadRoute string = "/form/upload"
	FormActionRoute     string = "/form/action"
	FormLiveRoute       string = "/form/live"
	FormRoute           string = "/form"
	FormActions         string = "/actions/"

	RepeaterAdd string = "/add"

	DefaultIDRouteParam string = "{id}"

	SSERoute                    string = "/ir/sse"
	PersistedNotificationsRoute string = "/ir/notifications"
	NavRoute                    string = "/ir/nav"
)
