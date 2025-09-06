package views

const (
	// Pages
	BasePanelPage  = "page::base"
	PagePanelForm  = "page::panel:form"
	PagePanelTable = "page::panel:table"

	// Form
	FormViewBase = "table::view:base"

	// Nav
	NavBar           = "nav::bar"
	NavLinkGroup     = "nav::link-group"
	NavLink          = "nav::link"
	NavHeader        = "nav::header"
	NavSideBarFooter = "nav::side:footer"
	NavTopBarFooter  = "nav::top:footer"

	// Table
	TableViewBase = "table::view:base"
	TableViewData = "table::view:data"
	TableViewRow  = "table::view:row"

	// HeaderWidgetsArr
	StatWidget  = "widget::stat"
	ChartWidget = "widget::chart"
	TableWidget = "widget::table"

	// FieldsArr
	Button         = "field::button"
	Input          = "field::input"
	Radio          = "field::radio"
	Select         = "field::select"
	DateTimePicker = "field::datetime-picker"
	TextArea       = "field::textarea"

	// Layout
	Grid    = "layout::grid"
	Section = "layout::section"

	// ActionsArr
	ActionView = "action::view"

	// Error Pages
	ErrorView                    = "view::error"
	ErrorNotFoundView            = "view::not-found"
	ErrorInternalServerErrorView = "view::internal-server-error"
	ErrorForbiddenPageView       = "view::forbidden-page"
	ErrorUnauthorizedView        = "view::unauthorized"
	ErrorBadRequestView          = "view::bad-request"
	ErrorServiceUnavailableView  = "view::service-unavailable"

	// Menu
	LayoutMenu = "layout::menu"

	// FieldSets
	TextFieldSet = "fieldset::text"
)
