package views

const (
	// Pages (panel container + specialized panel pages)
	PagePanelBase  = "page::view:panel:base"
	PagePanelForm  = "page::view:panel:form"
	PagePanelTable = "page::view:panel:table"

	// Defaults
	Dashboard = "page::view:dashboard"

	// External Pages
	PageLogin     = "page::view:login"
	PageLoginForm = "page::view:login:form"
	PanelPage     = "page::view:panel"
	BasePage      = "page::view:base"

	// Form
	FormViewBase     = "form::view:base"
	FormViewExternal = "form::view:external"
	// FormViewModal renders a form wrapped in modal-dialog chrome
	// (header with title + description above the form).
	FormViewModal = "form::view:modal"

	// Navigation
	NavBar           = "nav::view:bar"
	NavLinkGroup     = "nav::view:link-group"
	NavLink          = "nav::view:link"
	NavTopMenu       = "nav::view:top:menu"
	NavSideBarFooter = "nav::view:side:footer"
	NavTopBarFooter  = "nav::view:top:footer"

	// Table
	TableViewBase   = "table::view:base"
	TableViewData   = "table::view:data"
	TableViewRow    = "table::view:rows"
	TableRow        = "table::view:row"
	TablePagination = "table::view:pagination"
	TableFooter     = "table::view:footer"

	// Table Acitons
	TableHeaderAction   = "table::view:header:action"
	TableRowAction      = "table::view:row:action"
	TableBulkAction     = "table::view:bulk:action"
	TableGroupedActions = "table::view:grouped:actions"

	// Table Filters
	TableSwitchFilter = "table::view:filter:switch"
	TableInputFilter  = "table::view:filter:input"
	TableSelectFilter = "table::view:filter:select"
	TableDateFilter   = "table::view:filter:date"
	TableTabsFilter   = "table::view:filter:tabs"

	// Columns
	TextColumn   = "table::view:column:text"
	IconColumn   = "table::view:column:icon"
	BadgeColumn  = "table::view:column:badge"
	ImageColumn  = "table::view:column:image"
	SelectColumn = "table::view:column:select"
	CustomColumn = "table::view:column:custom"

	// Widgets
	StatWidget  = "widget::view:stat"
	ChartWidget = "widget::view:chart"
	TableWidget = "widget::view:table"
	FormWidget  = "widget::view:form-widget"

	// Fields
	FormInput        = "form::field:input"
	FormRadio        = "form::field:radio"
	FormRange        = "form::field:range"
	FormColor        = "form::field:color"
	FormSelect       = "form::field:select"
	FormSelectNative = "form::field:selectnative"
	FormSwitch       = "form::field:switch"
	FormTimePicker   = "form::field:datetime-picker"
	FormTextArea     = "form::field:textarea"
	FormFileUpload   = "form::field:file-upload"

	// Fields Other
	SelectSearch = "field::view:select:search"

	// Builders
	TabButtons = "builder::view:tab-buttons"

	// Layout
	Grid         = "layout::view:grid"
	Card         = "layout::view:card"
	FieldSet     = "layout::view:fieldset"
	Repeater     = "layout::view:repeater"
	RepeaterCard = "layout::view:repeater-card"
	TabContainer = "layout::view:tab-container"
	Tab          = "layout::view:tab"
	Wizard       = "layout::view:wizard"
	WizardStep   = "layout::view:wizard:step"

	// Blocks
	Button            = "block::view:button"
	Menu              = "block::view:menu"
	MenuAction        = "block::view:menu:action"
	InputBlock        = "block::view:input"
	SwitchBlock       = "block::view:switch"
	RangeBlock        = "block::view:range"
	ColorBlock        = "block::view:color"
	RadioBlock        = "block::view:radio"
	SelectBlock       = "block::view:select"
	SelectNativeBlock = "block::view:select:native"
	TimePickerBlock   = "block::view:time-picker"
	FileUploadBlock   = "block::view:file-upload"
	TextAreaBlock     = "block::view:textarea"

	// Actions
	ActionView = "action::view:base"

	// Error pages
	ErrorView                    = "error::view:base"
	ErrorNotFoundView            = "error::view:not-found"
	ErrorInternalServerErrorView = "error::view:internal-server-error"
	ErrorForbiddenPageView       = "error::view:forbidden"
	ErrorUnauthorizedView        = "error::view:unauthorized"
	ErrorBadRequestView          = "error::view:bad-request"
	ErrorServiceUnavailableView  = "error::view:service-unavailable"

	// Menu
	LayoutMenu = "menu::view:layout"

	// Fieldsets
	TextFieldSet = "fieldset::view:text"

	// Static
	ThemeSwitcher               = "static::view:theme-switcher"
	SidebarSwitcher             = "static::view:sidebar-switcher"
	SidebarCollapser            = "static::view:sidebar-collapser"
	DatabaseNotificationTrigger = "static::view:database-notification-trigger"

	// Notifications
	Notification = "notification::view:base"
)
