package resolvers

const (
	// Field
	BaseFieldResolver           = "field::resolver:base"
	BaseFormFieldResolver       = "field::resolver:form:base"
	BaseFormFieldLayoutResolver = "field::resolver:form:layout"
	ButtonResolver              = "field::resolver:button"
	InputResolver               = "field::resolver:input"
	RangeResolver               = "field::resolver:range"
	ColorResolver               = "field::resolver:color"
	RadioResolver               = "field::resolver:radio"
	TextAreaResolver            = "field::resolver:text-area"
	SwitchResolver              = "field::resolver:switch"
	TimeResolver                = "field::resolver:data-selector"
	SelectResolver              = "field::resolver:select"
	SelectSearchResolver        = "field::resolver:select:search"
	SelectNativeResolver        = "field::resolver:select:native"
	FileUploadResolver          = "field::resolver:file-upload"
	FileUploadConfigResolver    = "field::resolver:file-upload:config"
	CustomResolver              = "field::resolver:custom"

	// Actions
	BaseActionResolver = "action::resolver:base"

	// Table
	TableResolver     = "table::resolver"
	TableCellResolver = "table::resolver:cell"

	// Table Actions
	TableRowAction         = "table::resolver:action"
	TableHeaderAction      = "table::resolver:header-action"
	BulkActionResolver     = "table::resolver:bulk-action"
	GroupedActionResolver  = "table::resolver:grouped-action"
	RowContextMenuResolver = "table::resolver:row:context-menu"

	// Columns
	TextColumnResolver   = "table::resolver:text"
	BaseColumnResolver   = "table::resolver:base"
	IconColumnResolver   = "table::resolver:icon"
	BadgeColumnResolver  = "table::resolver:base"
	ImageColumnResolver  = "table::resolver:image"
	CustomColumnResolver = "table::resolver:custom"
	SelectColumnResolver = "table::resolver:select"

	// Layout
	GridResolver         = "layout::resolver:grid"
	CardResolver         = "layout::resolver:card"
	FieldSetResolver     = "layout::resolver:fieldset"
	RepeaterResolver     = "layout::resolver:repeater"
	RepeaterCardResolver = "layout::resolver:repeater:card"
	TabContainerResolver = "layout::resolver:tab-container"
	TabResolver          = "layout::resolver:tab"
	WizardResolver       = "layout::resolver:wizard"
	WizardStepResolver   = "layout::resolver:wizard:step"

	// Page (panel pages and specialized pages)
	BasePanelPageResolver       = "page::resolver:panel:base"
	FormPageResolver            = "page::resolver:panel:form"
	TablePageResolver           = "page::resolver:panel:table"
	RecordFormPanelPageResolver = "page::resolver:panel:record:form"
	FormPanelPageResolver       = "page::resolver:panel:record:form"
	CustomPanelPageResolver     = "page::resolver:panel:custom"

	// Page New
	TablePanelPageResolver = "page::resolver:panel:table:new"
	FormPageResolverNew    = "page::resolver:new:form"

	// Navigation
	PanelNavElementResolver = "page::resolver:nav:element"
	PageTabResolver         = "page::resolver:nav:tab"

	// Form
	FormDefinitionResolver = "form::resolver:definition"
	FormTreeRootResolver   = "form::resolver:tree:root"
	FormResolverFill       = "form::resolver:form"
	FormValidator          = "form::resolver:validator"
	FormResolverLive       = "form::resolver:live"
	FormResolverAction     = "form::resolver:action"
	FormFileUploadResolver = "form::resolver:file-upload"

	// FormLifeCycleManager
	FormLifecycleResolverNormal = "form::resolver:normal"
	FormLifecycleResolverLive   = "form::resolver:live"
	FormLifecycleResolverAction = "form::resolver:action"

	// Widgets
	WidgetResolver      = "widget::resolver"
	TableWidgetResolver = "widget::resolver:table"
	FormWidgetResolver  = "widget::resolver:form"
	ChartWidgetResolver = "widget::resolver:chart"
	StatsWidgetResolver = "widget::resolver:stats"
	StatResolver        = "widget::resolver:stat"

	// Table
	TableResolverList = "table::resolver:list"

	// Actions
	ActionResolver             = "action::resolver"
	ActionResolverRecord       = "action::resolver:record"
	ActionResolverAction       = "action::resolver:action"
	ActionResolverRecordAction = "action::resolver:record:action"

	// Menu
	MenuResolver = "menu::resolver"

	// Fieldsets
	TextResolver = "fieldset::resolver:text"
)
