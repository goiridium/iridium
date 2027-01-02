package routes

const (
	DefaultRoutePrefixAdmin         string = "/admin"
	DefaultNamePrefixAdmin          string = "admin"
	DefaultHeaderActionsPrefix      string = "/header-actions/"
	DefaultTableRowActionsPrefix    string = "/table/actions/{" + TableRowParam + "}/"
	DefaultTableRowClickAction      string = "/table/row/click/{" + TableRowParam + "}/"
	DefaultTableHeaderActionsPrefix string = "/table/header-actions/"
	DefaultTableBulkActionPrefix    string = "/table/bulk-actions/"

	// TableRowParam and TableColumnParam name the row and the column in a
	// table's own routes, so the page showing the table can have an {id} or a
	// {column} in its route.
	TableRowParam    string = "iridiumRow"
	TableColumnParam string = "iridiumColumn"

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

	// LoginRoute is where a panel's login page is, beneath the panel's path.
	LoginRoute string = "/login"

	SSERoute                    string = "/ir/sse"
	PersistedNotificationsRoute string = "/ir/notifications"
	NavRoute                    string = "/ir/nav"

	// NavRouteHeader carries a page's signed route values to the sidebar,
	// and back on the sidebar's refresh.
	NavRouteHeader string = "Iridium-Nav-Route"

	// BackgroundHeader is "true" on a request a page makes by itself, such
	// as a poll or a live refresh with nobody using the page. It is not
	// activity: the user's session isn't renewed for it.
	BackgroundHeader string = "X-Iridium-Background"

	// SignInHeader is "true" on an answer whose HX-Redirect sends the user to
	// sign in. A page with unsaved edits stays, and links there instead.
	SignInHeader string = "X-Iridium-Sign-In"
)
