package overrides_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/bootstrap/views"
	iridiumconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/components/nested"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/panel"
	corePanel "github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	tableAction "github.com/goiridium/iridium/core/table/action"
	"github.com/goiridium/iridium/core/table/column"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/table/filter"
	widgetTable "github.com/goiridium/iridium/core/widget/table"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/iridiumgo/iridium-icons/icon/icons"
)

// guarded is the one model these overrides are made for.
type guarded struct {
	ID         uint
	Name       string
	Status     string
	Kind       string
	Mode       string
	Choice     string
	Notes      string
	Active     bool
	Colour     string
	Founded    time.Time
	Score      float64
	Logo       string
	Extra      string
	Items      []guardedItem
	Attributes []collections.Pair[string, string]
}

type guardedItem struct {
	Label string
}

var guardedOptions = []collections.Pair[string, string]{{Key: "a", Value: "A"}, {Key: "b", Value: "B"}}

// countResolver overrides the resolver name for one model's types with one
// that counts its calls and returns what Iridium's own returns.
func countResolver[T any, M any, C context.CustomContext](name string) func() int64 {
	var calls atomic.Int64
	bootstrap.OverrideResolver(name, func(ctx C, v T) (M, error) {
		calls.Add(1)
		own, ok := bootstrap.ResolverFor[T, M, C](name)
		if !ok {
			var zero M
			return zero, fmt.Errorf("no resolver %s to wrap", name)
		}
		return own(ctx, v)
	})
	return calls.Load
}

// countView overrides the view name for one model's payload type with one
// that counts its calls and renders Iridium's own.
func countView[U any](name string) func() int64 {
	var calls atomic.Int64
	bootstrap.OverrideView(name, func(u U) (templ.Component, error) {
		calls.Add(1)
		own, ok := bootstrap.ViewFor[U](name)
		if !ok {
			return nil, fmt.Errorf("no view %s to wrap", name)
		}
		return own(u)
	})
	return calls.Load
}

func guardedTable(d *slicedriver.SliceDriver[guarded]) *table.TableDefinition[guarded] {
	return table.NewTable[guarded](d).
		Columns(
			tableComponents.NewTextColumnResolvable[guarded]("Name"),
			tableComponents.NewBadgeColumnResolvable[guarded]("Status"),
			tableComponents.NewIconColumnResolvable[guarded]("Kind").Icon(icons.Building),
			tableComponents.NewImageColumnResolvable[guarded]("Logo"),
			tableComponents.NewSelectColumnResolvable[guarded]("Mode").Options(guardedOptions),
			tableComponents.NewCustomColumnResolvable[guarded]("Extra").Component(templ.Raw(`<span>extra</span>`)),
		).
		Filters(filter.NewTabFilterResolvable[guarded]("Status").Tabs(guardedOptions)).
		HeaderActions(tableAction.NewHeaderActionResolvable[guarded]("add").
			Callback(func(*ctxTable.Table[guarded]) error { return nil })).
		BulkActions(tableAction.NewBulkActionResolvable[guarded]("verify", nil).
			Callback(func(*ctxTable.TableBulkAction[guarded]) error { return nil })).
		RowActions(tableAction.NewRowActionResolvable[guarded]("open", nil).
			Callback(func(*ctxTable.TableRowAction[guarded]) error { return nil })).
		GroupedActions(tableAction.NewRowGroupedActionsResolvable[guarded]().
			MenuActions(actions.NewMenuActionResolvable[*ctxTable.TableRowAction[guarded], guarded]("archive").
				Callback(func(*ctxTable.TableRowAction[guarded]) error { return nil })))
}

func guardedForm(d *slicedriver.SliceDriver[guarded]) *form.FormDefinitionResolvable[guarded] {
	return form.NewForm[guarded](d).
		Schema(
			layout.NewGridResolvable[guarded]("Main").Schema(
				components.NewInputResolvable[guarded, string]("Name"),
				components.NewSelectResolvable[guarded, string]("Kind").Options(guardedOptions),
				components.NewSelectResolvable[guarded, string]("Mode").Options(guardedOptions).Native(),
				components.NewRadioResolvable[guarded, string]("Choice").Options(guardedOptions),
			),
			layout.NewCardResolvable[guarded]("Details").Schema(
				components.NewTextAreaResolvable[guarded, string]("Notes"),
				components.NewSwitchResolvable[guarded, bool]("Active"),
			),
			layout.NewFieldSetResolvable[guarded]("Look").Schema(
				components.NewColorResolvable[guarded, string]("Colour"),
				components.NewRangeResolvable[guarded, float64]("Score"),
			),
			tabs.NewTabContainerResolvable[guarded]("Tabs").Schema(
				tabs.NewTabResolvable[guarded]("Dates").Schema(
					components.NewTimeResolvable[guarded, time.Time]("Founded"),
				),
			),
			repeater.NewRepeaterResolvable[guarded]("Items").Schema(
				components.NewInputResolvable[guarded, string]("Label"),
			),
			repeater.NewKeyValueResolvable[guarded]("Attributes"),
		).
		Action(func(*ctxForm.FormSubmit[guarded]) error { return nil })
}

func guardedWizardForm(d *slicedriver.SliceDriver[guarded]) *form.FormDefinitionResolvable[guarded] {
	return form.NewForm[guarded](d).
		Schema(
			wizard.NewWizardResolvable[guarded]("Wizard").Schema(
				wizard.NewWizardStepResolvable[guarded]("Files").Schema(
					components.NewFileUploadResolvable[guarded]("Logo").Path("logos"),
					components.NewCustomResolvable[guarded]("Extra").Component(templ.Raw(`<span>extra</span>`)),
				),
			),
		).
		Action(func(*ctxForm.FormSubmit[guarded]) error { return nil })
}

// serveGuarded starts an app with one resource for the guarded model: its
// table, a create page, record pages, a wizard and a page with a table widget.
func serveGuarded(t *testing.T) *http.ServeMux {
	t.Helper()
	rows := []guarded{{ID: 1, Name: "Ada", Status: "a", Kind: "a", Mode: "a", Choice: "a", Items: []guardedItem{{Label: "first"}}}}
	d := slicedriver.NewSliceDriver(&rows, nil)

	cfg := iridiumconfig.NewIridiumConfig()
	// Test-only keys - never use these values in production
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = "test"

	mux := http.NewServeMux()
	iridium.NewIridiumApp(cfg).
		RegisterPanels(corePanel.NewPanel(mux).
			ID("test").
			Path("test").
			PanelItems(resource.NewResource[guarded]("Guarded").Pages(
				panel.NewPanelTablePage[guarded]("", "", guardedTable(d)),
				panel.NewPanelFormPage[guarded]("create", "create", guardedForm(d)),
				panel.NewPanelFormRecordPage[guarded]("edit", "{id}/edit", guardedForm(d)),
				panel.NewPanelFormRecordPage[guarded]("view", "{id}/view", guardedForm(d).Disabled()).
					Operation(enum.FormOperationView.String()),
				panel.NewPanelFormPage[guarded]("wizard", "wizard", guardedWizardForm(d)),
				panel.NewCustomPanelPage("Widgets", "widgets").
					HeaderWidgets(widgetTable.NewTableWidgetResolvable("table", guardedTable(d))),
			)).
			Middleware(middleware.RecoveryMiddleware, middleware.SecurityHeaders)).
		Initialize(mux)
	return mux
}

// An app replaces one of Iridium's views or resolvers for one model by
// overriding it for that model's own types. Iridium looks views and resolvers
// up by the exact types it renders, so code that stops asking for a model's
// own types still compiles, and the app's override is silently never used.
// Each override here is for the guarded model alone, and each must be asked
// when its pages render.
func TestAnOverrideForOneModelsTypesRuns(t *testing.T) {
	type M = guarded
	overrides := map[string]func() int64{
		// Fields and layouts.
		"input field":       countResolver[*components.InputResolvable[M, string], *components.InputConcrete, *ctxForm.Field[M]](resolvers.InputResolver),
		"select field":      countResolver[*components.SelectResolvable[M, string], *components.SelectConcrete, *ctxForm.Field[M]](resolvers.SelectResolver),
		"native select":     countResolver[*components.SelectResolvable[M, string], *components.SelectNativeConcrete, *ctxForm.Field[M]](resolvers.SelectNativeResolver),
		"radio field":       countResolver[*components.RadioResolvable[M, string], *components.RadioConcrete, *ctxForm.Field[M]](resolvers.RadioResolver),
		"text area":         countResolver[*components.TextAreaResolvable[M, string], *components.TextAreaConcrete, *ctxForm.Field[M]](resolvers.TextAreaResolver),
		"switch field":      countResolver[*components.SwitchResolvable[M, bool], *components.SwitchConcrete, *ctxForm.Field[M]](resolvers.SwitchResolver),
		"colour field":      countResolver[*components.ColorResolvable[M, string], *components.ColorConcrete, *ctxForm.Field[M]](resolvers.ColorResolver),
		"time field":        countResolver[*components.TimeResolvable[M, time.Time], *components.TimeConcrete, *ctxForm.Field[M]](resolvers.TimeResolver),
		"range field":       countResolver[*components.RangeResolvable[M, float64], *components.RangeConcrete, *ctxForm.Field[M]](resolvers.RangeResolver),
		"file upload":       countResolver[*components.FileUploadResolvable[M, string], *components.FileUploadConcrete, *ctxForm.Field[M]](resolvers.FileUploadResolver),
		"file upload setup": countResolver[*nested.FileUploadConfigResolvable[M], *nested.FileUploadConfigConcrete, *ctxForm.Field[M]](resolvers.FileUploadConfigResolver),
		"custom field":      countResolver[*components.CustomResolvable[M], *components.CustomConcrete, *ctxForm.Field[M]](resolvers.CustomResolver),
		"field base":        countResolver[*field.BaseFieldResolvable[M], *field.BaseFieldConcrete, *ctxForm.Field[M]](resolvers.BaseFieldResolver),
		"form field base":   countResolver[*field.BaseFormFieldResolvable[M], *field.BaseFormFieldConcrete, *ctxForm.Field[M]](resolvers.BaseFormFieldResolver),
		"layout base":       countResolver[*field.BaseFormFieldLayoutResolvable[M], *field.BaseFormFieldLayoutConcrete, *ctxForm.Field[M]](resolvers.BaseFormFieldLayoutResolver),
		"grid":              countResolver[*layout.GridResolvable[M], *layout.GridConcrete, *ctxForm.Field[M]](resolvers.GridResolver),
		"card":              countResolver[*layout.CardResolvable[M], *layout.CardConcrete, *ctxForm.Field[M]](resolvers.CardResolver),
		"field set":         countResolver[*layout.FieldSetResolvable[M], *layout.FieldSetConcrete, *ctxForm.Field[M]](resolvers.FieldSetResolver),
		"tabs":              countResolver[*tabs.TabContainerResolvable[M], *tabs.TabContainerConcrete, *ctxForm.Field[M]](resolvers.TabContainerResolver),
		"tab":               countResolver[*tabs.TabResolvable[M], *tabs.TabConcrete, *ctxForm.Field[M]](resolvers.TabResolver),
		"repeater":          countResolver[*repeater.RepeaterResolvable[M], *repeater.RepeaterConcrete, *ctxForm.Field[M]](resolvers.RepeaterResolver),
		"repeater card":     countResolver[*repeater.RepeaterCardResolvable[M], *repeater.RepeaterCardConcrete, *ctxForm.Field[M]](resolvers.RepeaterCardResolver),
		"key-value":         countResolver[*repeater.KeyValueResolvable[M], *repeater.KeyValueConcrete, *ctxForm.Field[M]](resolvers.KeyValueResolver),
		"wizard":            countResolver[*wizard.WizardResolvable[M], *wizard.WizardConcrete, *ctxForm.Field[M]](resolvers.WizardResolver),
		"wizard step":       countResolver[*wizard.WizardStepResolvable[M], *wizard.WizardStepConcrete, *ctxForm.Field[M]](resolvers.WizardStepResolver),

		// The form.
		"form definition": countResolver[*form.FormDefinitionResolvable[M], *form.FormDefinitionConcrete[M], *ctxForm.FormSubmit[M]](resolvers.FormDefinitionResolver),
		"form":            countResolver[*form.FormResolvable[M], *form.FormConcrete, *ctxForm.FormSubmit[M]](resolvers.FormResolverFill),

		// The table, its columns and filter.
		"table":              countResolver[*table.TableResolvable[M], *table.TableConcrete[M], *ctxDriver.Column](resolvers.TableResolver),
		"table rows":         countResolver[*table.TableResolvable[M], *table.TableInstance, *ctxDriver.Column](resolvers.TableResolverList),
		"column base":        countResolver[*column.ColumnResolvable[M], *column.ColumnConcrete[M], *ctxDriver.Column](resolvers.BaseColumnResolver),
		"column base cell":   countResolver[*column.ColumnConcrete[M], *column.ColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.BaseColumnResolver),
		"column cell":        countResolver[*column.ColumnCellResolvable[M], *column.ColumnCellConcrete[M], *ctxDriver.TableCell[M]](resolvers.TableCellResolver),
		"text column":        countResolver[*tableComponents.TextColumnResolvable[M], *tableComponents.TextColumnConcrete[M], *ctxDriver.Column](resolvers.TextColumnResolver),
		"text column cell":   countResolver[*tableComponents.TextColumnConcrete[M], *tableComponents.TextColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.TextColumnResolver),
		"text column view":   countView[*tableComponents.TextColumnInstance[M]](views.TextColumn),
		"text cell":          countResolver[*tableComponents.TextColumnCellResolvable[M], *tableComponents.TextColumnCellConcrete, *ctxDriver.TableCell[M]](resolvers.TextColumnResolver),
		"badge column":       countResolver[*tableComponents.BadgeColumnResolvable[M], *tableComponents.BadgeColumnConcrete[M], *ctxDriver.Column](resolvers.BadgeColumnResolver),
		"badge column cell":  countResolver[*tableComponents.BadgeColumnConcrete[M], *tableComponents.BadgeColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.BadgeColumnResolver),
		"badge column view":  countView[*tableComponents.BadgeColumnInstance[M]](views.BadgeColumn),
		"badge cell":         countResolver[*tableComponents.BadgeColumnCellResolvable[M], *tableComponents.BadgeColumnCellConcrete, *ctxDriver.TableCell[M]](resolvers.BadgeColumnResolver),
		"icon column":        countResolver[*tableComponents.IconColumnResolvable[M], *tableComponents.IconColumnConcrete[M], *ctxDriver.Column](resolvers.IconColumnResolver),
		"icon column cell":   countResolver[*tableComponents.IconColumnConcrete[M], *tableComponents.IconColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.IconColumnResolver),
		"icon column view":   countView[*tableComponents.IconColumnInstance[M]](views.IconColumn),
		"icon cell":          countResolver[*tableComponents.IconColumnCellResolvable[M], *tableComponents.IconColumnCellConcrete, *ctxDriver.TableCell[M]](resolvers.IconColumnResolver),
		"image column":       countResolver[*tableComponents.ImageColumnResolvable[M], *tableComponents.ImageColumnConcrete[M], *ctxDriver.Column](resolvers.ImageColumnResolver),
		"image column cell":  countResolver[*tableComponents.ImageColumnConcrete[M], *tableComponents.ImageColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.ImageColumnResolver),
		"image column view":  countView[*tableComponents.ImageColumnInstance[M]](views.ImageColumn),
		"image cell":         countResolver[*tableComponents.ImageColumnCellResolvable[M], *tableComponents.ImageColumnCellConcrete, *ctxDriver.TableCell[M]](resolvers.ImageColumnResolver),
		"select column":      countResolver[*tableComponents.SelectColumnResolvable[M], *tableComponents.SelectColumnConcrete[M], *ctxDriver.Column](resolvers.SelectColumnResolver),
		"select column cell": countResolver[*tableComponents.SelectColumnConcrete[M], *tableComponents.SelectColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.SelectColumnResolver),
		"select column view": countView[*tableComponents.SelectColumnInstance[M]](views.SelectColumn),
		"custom column":      countResolver[*tableComponents.CustomColumnResolvable[M], *tableComponents.CustomColumnConcrete[M], *ctxDriver.Column](resolvers.CustomColumnResolver),
		"custom column cell": countResolver[*tableComponents.CustomColumnConcrete[M], *tableComponents.CustomColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.CustomColumnResolver),
		"custom column view": countView[*tableComponents.CustomColumnInstance[M]](views.CustomColumn),
		"custom cell":        countResolver[*tableComponents.CustomColumnCellResolvable[M], *tableComponents.CustomColumnCellConcrete, *ctxDriver.TableCell[M]](resolvers.CustomColumnResolver),
		"tab filter view":    countView[*filter.TabFilterConcrete[M]](views.TableTabsFilter),

		// The table's actions and their buttons.
		"row action":          countResolver[*actions.ActionResolvable[*ctxTable.TableRowAction[M], *ctxTable.TableRowAction[M], M], *actions.ActionConcrete, *ctxTable.TableRowAction[M]](resolvers.BaseActionResolver),
		"bulk action":         countResolver[*actions.ActionResolvable[*ctxTable.TableBulkAction[M], *ctxTable.Table[M], M], *actions.ActionConcrete, *ctxTable.Table[M]](resolvers.BaseActionResolver),
		"header action":       countResolver[*actions.ActionResolvable[*ctxTable.Table[M], *ctxTable.Table[M], M], *actions.ActionConcrete, *ctxTable.Table[M]](resolvers.BaseActionResolver),
		"grouped actions":     countResolver[*tableAction.RowGroupedActionsResolvable[M], *tableAction.RowGroupedActionsConcrete, *ctxTable.TableRowAction[M]](resolvers.GroupedActionResolver),
		"row action button":   countResolver[*blocks.ButtonResolvable[*ctxTable.TableRowAction[M]], *blocks.ButtonConcrete, *ctxTable.TableRowAction[M]](resolvers.ButtonResolver),
		"table action button": countResolver[*blocks.ButtonResolvable[*ctxTable.Table[M]], *blocks.ButtonConcrete, *ctxTable.Table[M]](resolvers.ButtonResolver),

		// Pages and widgets.
		"table page":       countResolver[*panel.PanelTablePage[M], *panel.PanelPageInstance, *ctxPanel.PanelPage](resolvers.TablePanelPageResolver),
		"form page":        countResolver[*panel.PanelFormPage[M], *panel.PanelPageInstance, *ctxPanel.PanelPage](resolvers.FormPanelPageResolver),
		"record form page": countResolver[*panel.PanelFormRecordPage[M], *panel.PanelPageInstance, *ctxPanel.PanelPageRecord[M]](resolvers.RecordFormPanelPageResolver),
		"record page base": countResolver[*panel.PanelPageResolvable[*ctxPanel.PanelPageRecord[M]], *panel.PanelPageConcrete, *ctxPanel.PanelPageRecord[M]](resolvers.BasePanelPageResolver),
		"table widget":     countResolver[*widgetTable.TableWidgetResolvable[M], *widgetTable.TableWidgetInstance, *ctxWidget.Widget](resolvers.TableWidgetResolver),
	}

	mux := serveGuarded(t)
	for _, path := range []string{"/test/guarded", "/test/guarded/create", "/test/guarded/1/edit", "/test/guarded/1/view", "/test/guarded/wizard", "/test/guarded/widgets"} {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET %s: %d\n%s", path, recorder.Code, recorder.Body)
		}
	}
	for name, calls := range overrides {
		if calls() == 0 {
			t.Errorf("the %s override for one model was never asked", name)
		}
	}
}
