package resolvers

const (
	// Field
	BaseFieldResolver           = "field::resolver:base"
	BaseFormFieldResolver       = "field::resolver:form:base"
	BaseFormFieldLayoutResolver = "field::resolver:form:layout"
	ButtonResolver              = "button::resolver"
	InputResolver               = "input::resolver"

	// Layout
	GridResolver    = "layout::resolver:grid"
	SectionResolver = "layout::resolver:section"

	// Page
	BasePanelPageResolver = "page::resolver:base"
	FormPageResolver      = "page::resolver:form"
	TablePageResolver     = "page::resolver:table"

	// Form
	FormTreeRootResolver = "table::resolver:tree:root"
	FormResolver         = "table::resolver:form"
	FormValidator        = "table::resolver:validator"
	FormResolverLive     = "table::resolver:live"
	FormResolverAction   = "table::resolver:action"

	// Widgets
	WidgetResolver      = "widget::resolver"
	TableWidgetResolver = "widget::table:resolver"
	ChartWidgetResolver = "widget::chart:resolver"
	StatsWidgetResolver = "widget::stats:resolver"
	StatResolver        = "widget::stat:resolver"

	// Table
	TableResolverList = "table::resolver:list"

	// ActionsArr
	ActionResolver             = "action::resolver"
	ActionResolverRecord       = "action::resolver:record"
	ActionResolverAction       = "action::resolver:action"
	ActionResolverRecordAction = "action::resolver:record:action"

	// Menu
	MenuResolver = "menu::resolver"

	// FieldSets
	TextResolver = "fieldset::resolver:text"
)
