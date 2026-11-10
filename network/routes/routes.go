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
	FormSearchRoute     string = "/form/search"
	FormActionRoute     string = "/form/action"
	FormLiveRoute       string = "/form/live"
	FormRoute           string = "/form"
	FormActions         string = "/actions/"

	RepeaterAdd string = "/add"

	DefaultIDRouteParam string = "{id}"

	SSERoute                    string = "/ir/sse"
	PersistedNotificationsRoute string = "/ir/notifications"
	NavRoute                    string = "/ir/nav"

	// NavRouteHeader carries a page's signed route values to the sidebar,
	// and back on the sidebar's refresh.
	NavRouteHeader string = "Iridium-Nav-Route"
)
