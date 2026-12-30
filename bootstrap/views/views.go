// Package views names Iridium's views, for an app that overrides one
// (bootstrap.OverrideView), wraps one (bootstrap.ViewFor) or renders one in a
// view of its own.
package views

import (
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/core/layout/navigation"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/widget/chart"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/core/widget/tablewidget"
	"github.com/goiridium/iridium/internal/viewname"
	rootpage "github.com/goiridium/iridium/view/root/page"
)

// Name is the name of a view that renders a U. A view is found by its name and
// the type of its payload together, so an override written for another type
// would never run: with the type in the name, it doesn't compile.
//
// The names of the views that take a type of each model (the columns and the
// tab filter) are plain strings, as are those of static views. An override
// of a column's view takes a model's *columns.TextColumnInstance[Order], or
// the *columns.TextCell that every model's cell renders through.
type Name[U any] string

const (
	// Standalone pages
	PageLogin                                    = viewname.PageLogin
	PageLoginForm                                = viewname.PageLoginForm
	PanelPage     Name[*pages.PanelPageInstance] = viewname.PanelPage
	BasePage      Name[*page.BasePageInstance]   = viewname.BasePage

	// Form
	FormViewBase Name[*form.FormConcrete] = viewname.FormViewBase
	// FormViewModal renders a form wrapped in modal-dialog chrome
	// (header with title + description above the form).
	FormViewModal Name[*form.FormConcrete] = viewname.FormViewModal

	// Navigation
	NavBar       Name[*navigation.NavBar]       = viewname.NavBar
	NavLinkGroup Name[*navigation.NavLinkGroup] = viewname.NavLinkGroup
	NavLink      Name[*navigation.NavLink]      = viewname.NavLink
	NavTopMenu   Name[*navigation.NavTopMenu]   = viewname.NavTopMenu

	// Table
	TableViewBase   Name[*table.TableInstance]       = viewname.TableViewBase
	TableViewData   Name[*table.TableInstance]       = viewname.TableViewData
	TableViewRow    Name[*table.TableInstance]       = viewname.TableViewRow
	TableRow        Name[*table.TableRowInstance]    = viewname.TableRow
	TablePagination Name[*table.PaginationConcrete]  = viewname.TablePagination
	TableFooter     Name[*table.TableFooterConcrete] = viewname.TableFooter

	// Table actions and filters
	TableGroupedActions Name[*tableactions.RowGroupedActionsConcrete] = viewname.TableGroupedActions
	TableTabsFilter                                                   = viewname.TableTabsFilter

	// Columns
	TextColumn   = viewname.TextColumn
	IconColumn   = viewname.IconColumn
	BadgeColumn  = viewname.BadgeColumn
	ImageColumn  = viewname.ImageColumn
	SelectColumn = viewname.SelectColumn
	CustomColumn = viewname.CustomColumn

	// Widgets
	StatWidget  Name[*stats.StatsWidgetConcrete]       = viewname.StatWidget
	ChartWidget Name[*chart.ChartWidgetConcrete]       = viewname.ChartWidget
	TableWidget Name[*tablewidget.TableWidgetInstance] = viewname.TableWidget
	FormWidget  Name[*formwidget.FormWidgetInstance]   = viewname.FormWidget

	// Fields
	FormInput        Name[*fields.InputConcrete]        = viewname.FormInput
	FormRadio        Name[*fields.RadioConcrete]        = viewname.FormRadio
	FormRange        Name[*fields.RangeConcrete]        = viewname.FormRange
	FormColor        Name[*fields.ColorConcrete]        = viewname.FormColor
	FormSelect       Name[*fields.SelectConcrete]       = viewname.FormSelect
	FormSelectNative Name[*fields.SelectNativeConcrete] = viewname.FormSelectNative
	FormSwitch       Name[*fields.SwitchConcrete]       = viewname.FormSwitch
	FormTimePicker   Name[*fields.TimeConcrete]         = viewname.FormTimePicker
	FormTextArea     Name[*fields.TextAreaConcrete]     = viewname.FormTextArea
	FormFileUpload   Name[*fields.FileUploadConcrete]   = viewname.FormFileUpload

	// Display fields
	DisplayText     Name[*display.TextConcrete]     = viewname.DisplayText
	DisplayBadge    Name[*display.BadgeConcrete]    = viewname.DisplayBadge
	DisplayIcon     Name[*display.IconConcrete]     = viewname.DisplayIcon
	DisplayImage    Name[*display.ImageConcrete]    = viewname.DisplayImage
	DisplayColor    Name[*display.ColorConcrete]    = viewname.DisplayColor
	DisplayKeyValue Name[*display.KeyValueConcrete] = viewname.DisplayKeyValue
	DisplayRepeater Name[*display.RepeaterConcrete] = viewname.DisplayRepeater

	// Fields Other
	SelectSearch Name[collections.IOrderedMap[string, string]] = viewname.SelectSearch

	// Builders
	TabButtons Name[*blocks.TabButtonsConcrete] = viewname.TabButtons

	// Layout
	Grid         Name[*layout.GridConcrete]           = viewname.Grid
	Card         Name[*layout.CardConcrete]           = viewname.Card
	FieldSet     Name[*layout.FieldSetConcrete]       = viewname.FieldSet
	Repeater     Name[*repeater.RepeaterConcrete]     = viewname.Repeater
	RepeaterCard Name[*repeater.RepeaterCardConcrete] = viewname.RepeaterCard
	KeyValue     Name[*repeater.KeyValueConcrete]     = viewname.KeyValue
	TabContainer Name[*tabs.TabContainerConcrete]     = viewname.TabContainer
	Tab          Name[*tabs.TabConcrete]              = viewname.Tab
	Wizard       Name[*wizard.WizardConcrete]         = viewname.Wizard
	WizardStep   Name[*wizard.WizardStepConcrete]     = viewname.WizardStep

	// Blocks
	Button            Name[*blocks.ButtonConcrete]      = viewname.Button
	Menu              Name[*menu.MenuConcrete]          = viewname.Menu
	MenuAction        Name[*actions.MenuActionConcrete] = viewname.MenuAction
	InputBlock        Name[bfield.ITextInputBlock]      = viewname.InputBlock
	SwitchBlock       Name[bfield.ISwitchBlock]         = viewname.SwitchBlock
	RangeBlock        Name[bfield.IRangeBlock]          = viewname.RangeBlock
	ColorBlock        Name[bfield.IColorBlock]          = viewname.ColorBlock
	RadioBlock        Name[bfield.IRadioBlock]          = viewname.RadioBlock
	SelectBlock       Name[bfield.ISelectBlock]         = viewname.SelectBlock
	SelectNativeBlock Name[bfield.ISelectNativeBlock]   = viewname.SelectNativeBlock
	TimePickerBlock   Name[bfield.ITimeBlock]           = viewname.TimePickerBlock
	TextAreaBlock     Name[bfield.ITextAreaBlock]       = viewname.TextAreaBlock

	// Error pages
	ErrorView                    Name[*rootpage.ErrorPageData] = viewname.ErrorView
	ErrorNotFoundView                                          = viewname.ErrorNotFoundView
	ErrorInternalServerErrorView                               = viewname.ErrorInternalServerErrorView
	ErrorForbiddenPageView                                     = viewname.ErrorForbiddenPageView
	ErrorUnauthorizedView                                      = viewname.ErrorUnauthorizedView
	ErrorBadRequestView                                        = viewname.ErrorBadRequestView
	ErrorServiceUnavailableView                                = viewname.ErrorServiceUnavailableView

	// Static
	ThemeSwitcher    = viewname.ThemeSwitcher
	SidebarSwitcher  = viewname.SidebarSwitcher
	SidebarCollapser = viewname.SidebarCollapser

	// Notifications
	Notification Name[*notification.Notification] = viewname.Notification
)
