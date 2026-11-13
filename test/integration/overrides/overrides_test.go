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
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/fields/nested"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/pages"
	corePanel "github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/widget/tablewidget"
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
func countResolver[T any, M any, C ctxBase.CustomContext](name string) func() int64 {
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
	return table.New[guarded](d).
		Columns(
			columns.NewTextColumnResolvable[guarded]("Name"),
			columns.NewBadgeColumnResolvable[guarded]("Status"),
			columns.NewIconColumnResolvable[guarded]("Kind").Icon(icons.Building),
			columns.NewImageColumnResolvable[guarded]("Logo"),
			columns.NewSelectColumnResolvable[guarded]("Mode").Options(guardedOptions),
			columns.NewCustomColumnResolvable[guarded]("Extra").Component(templ.Raw(`<span>extra</span>`)),
		).
		Filters(filters.NewTabFilterResolvable[guarded]("Status").Tabs(guardedOptions)).
		HeaderActions(tableactions.NewHeaderActionResolvable[guarded]("add").
			Callback(func(*ctxTable.Table[guarded]) error { return nil })).
		BulkActions(tableactions.NewBulkActionResolvable[guarded]("verify").
			Callback(func(*ctxTable.TableBulkAction[guarded]) error { return nil })).
		RowActions(tableactions.NewRowActionResolvable[guarded]("open").
			Callback(func(*ctxTable.TableRowAction[guarded]) error { return nil })).
		GroupedActions(tableactions.NewRowGroupedActionsResolvable[guarded]().
			MenuActions(actions.NewMenuActionResolvable[*ctxTable.TableRowAction[guarded], guarded]("archive").
				Callback(func(*ctxTable.TableRowAction[guarded]) error { return nil })))
}

func guardedForm(d *slicedriver.SliceDriver[guarded]) *form.FormDefinitionResolvable[guarded] {
	return form.New[guarded](d).
		Schema(
			layout.NewGridResolvable[guarded]("Main").Schema(
				fields.NewInputResolvable[guarded]("Name"),
				fields.NewSelectResolvable[guarded]("Kind").Options(guardedOptions),
				fields.NewSelectResolvable[guarded]("Mode").Options(guardedOptions).Native(),
				fields.NewRadioResolvable[guarded]("Choice").Options(guardedOptions),
			),
			layout.NewCardResolvable[guarded]("Details").Schema(
				fields.NewTextAreaResolvable[guarded]("Notes"),
				fields.NewSwitchResolvable[guarded]("Active"),
			),
			layout.NewFieldSetResolvable[guarded]("Look").Schema(
				fields.NewColorResolvable[guarded]("Colour"),
				fields.NewRangeResolvable[guarded]("Score"),
			),
			tabs.NewTabContainerResolvable[guarded]("Tabs").Schema(
				tabs.NewTabResolvable[guarded]("Dates").Schema(
					fields.NewTimeResolvable[guarded]("Founded"),
				),
			),
			repeater.NewRepeaterResolvable[guarded]("Items").Schema(
				fields.NewInputResolvable[guarded]("Label"),
			),
			repeater.NewKeyValueResolvable[guarded]("Attributes"),
		).
		Action(func(*ctxForm.FormSubmit[guarded]) error { return nil })
}

func guardedWizardForm(d *slicedriver.SliceDriver[guarded]) *form.FormDefinitionResolvable[guarded] {
	return form.New[guarded](d).
		Schema(
			wizard.NewWizardResolvable[guarded]("Wizard").Schema(
				wizard.NewWizardStepResolvable[guarded]("Files").Schema(
					fields.NewFileUploadResolvable[guarded]("Logo").Path("logos"),
					fields.NewCustomResolvable[guarded]("Extra").Component(templ.Raw(`<span>extra</span>`)),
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
	d := slicedriver.New(&rows, nil)

	cfg := iridiumconfig.New()
	// Test-only keys - never use these values in production
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = iridiumconfig.EnvTest

	mux := http.NewServeMux()
	iridium.NewApp(cfg).
		RegisterPanels(corePanel.New(mux).
			ID("test").
			Path("test").
			PanelItems(resource.New[guarded]("Guarded").Pages(
				pages.NewPanelTablePage[guarded]("", "", guardedTable(d)),
				pages.NewPanelFormPage[guarded]("create", "create", guardedForm(d)),
				pages.NewPanelFormRecordPage[guarded]("edit", "{id}/edit", guardedForm(d)),
				pages.NewPanelFormRecordPage[guarded]("view", "{id}/view", guardedForm(d).Disabled()).
					Operation(enum.FormOperationView.String()),
				pages.NewPanelFormPage[guarded]("wizard", "wizard", guardedWizardForm(d)),
				pages.NewCustomPanelPage("Widgets", "widgets").
					HeaderWidgets(tablewidget.NewTableWidgetResolvable("table", guardedTable(d))),
			)).
			Middleware(middleware.Recovery, middleware.SecurityHeaders)).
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
		"input field":       countResolver[*fields.InputResolvable[M], *fields.InputConcrete, *ctxForm.Field[M]](resolvers.InputResolver),
		"select field":      countResolver[*fields.SelectResolvable[M], *fields.SelectConcrete, *ctxForm.Field[M]](resolvers.SelectResolver),
		"native select":     countResolver[*fields.SelectResolvable[M], *fields.SelectNativeConcrete, *ctxForm.Field[M]](resolvers.SelectNativeResolver),
		"radio field":       countResolver[*fields.RadioResolvable[M], *fields.RadioConcrete, *ctxForm.Field[M]](resolvers.RadioResolver),
		"text area":         countResolver[*fields.TextAreaResolvable[M], *fields.TextAreaConcrete, *ctxForm.Field[M]](resolvers.TextAreaResolver),
		"switch field":      countResolver[*fields.SwitchResolvable[M], *fields.SwitchConcrete, *ctxForm.Field[M]](resolvers.SwitchResolver),
		"colour field":      countResolver[*fields.ColorResolvable[M], *fields.ColorConcrete, *ctxForm.Field[M]](resolvers.ColorResolver),
		"time field":        countResolver[*fields.TimeResolvable[M], *fields.TimeConcrete, *ctxForm.Field[M]](resolvers.TimeResolver),
		"range field":       countResolver[*fields.RangeResolvable[M], *fields.RangeConcrete, *ctxForm.Field[M]](resolvers.RangeResolver),
		"file upload":       countResolver[*fields.FileUploadResolvable[M], *fields.FileUploadConcrete, *ctxForm.Field[M]](resolvers.FileUploadResolver),
		"file upload setup": countResolver[*nested.FileUploadConfigResolvable[M], *nested.FileUploadConfigConcrete, *ctxForm.Field[M]](resolvers.FileUploadConfigResolver),
		"custom field":      countResolver[*fields.CustomResolvable[M], *fields.CustomConcrete, *ctxForm.Field[M]](resolvers.CustomResolver),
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
		"text column":        countResolver[*columns.TextColumnResolvable[M], *columns.TextColumnConcrete[M], *ctxDriver.Column](resolvers.TextColumnResolver),
		"text column cell":   countResolver[*columns.TextColumnConcrete[M], *columns.TextColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.TextColumnResolver),
		"text column view":   countView[*columns.TextColumnInstance[M]](views.TextColumn),
		"text cell":          countResolver[*columns.TextColumnCellResolvable[M], *columns.TextColumnCellConcrete, *ctxDriver.TableCell[M]](resolvers.TextColumnResolver),
		"badge column":       countResolver[*columns.BadgeColumnResolvable[M], *columns.BadgeColumnConcrete[M], *ctxDriver.Column](resolvers.BadgeColumnResolver),
		"badge column cell":  countResolver[*columns.BadgeColumnConcrete[M], *columns.BadgeColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.BadgeColumnResolver),
		"badge column view":  countView[*columns.BadgeColumnInstance[M]](views.BadgeColumn),
		"badge cell":         countResolver[*columns.BadgeColumnCellResolvable[M], *columns.BadgeColumnCellConcrete, *ctxDriver.TableCell[M]](resolvers.BadgeColumnResolver),
		"icon column":        countResolver[*columns.IconColumnResolvable[M], *columns.IconColumnConcrete[M], *ctxDriver.Column](resolvers.IconColumnResolver),
		"icon column cell":   countResolver[*columns.IconColumnConcrete[M], *columns.IconColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.IconColumnResolver),
		"icon column view":   countView[*columns.IconColumnInstance[M]](views.IconColumn),
		"icon cell":          countResolver[*columns.IconColumnCellResolvable[M], *columns.IconColumnCellConcrete, *ctxDriver.TableCell[M]](resolvers.IconColumnResolver),
		"image column":       countResolver[*columns.ImageColumnResolvable[M], *columns.ImageColumnConcrete[M], *ctxDriver.Column](resolvers.ImageColumnResolver),
		"image column cell":  countResolver[*columns.ImageColumnConcrete[M], *columns.ImageColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.ImageColumnResolver),
		"image column view":  countView[*columns.ImageColumnInstance[M]](views.ImageColumn),
		"image cell":         countResolver[*columns.ImageColumnCellResolvable[M], *columns.ImageColumnCellConcrete, *ctxDriver.TableCell[M]](resolvers.ImageColumnResolver),
		"select column":      countResolver[*columns.SelectColumnResolvable[M], *columns.SelectColumnConcrete[M], *ctxDriver.Column](resolvers.SelectColumnResolver),
		"select column cell": countResolver[*columns.SelectColumnConcrete[M], *columns.SelectColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.SelectColumnResolver),
		"select column view": countView[*columns.SelectColumnInstance[M]](views.SelectColumn),
		"custom column":      countResolver[*columns.CustomColumnResolvable[M], *columns.CustomColumnConcrete[M], *ctxDriver.Column](resolvers.CustomColumnResolver),
		"custom column cell": countResolver[*columns.CustomColumnConcrete[M], *columns.CustomColumnInstance[M], *ctxDriver.TableCell[M]](resolvers.CustomColumnResolver),
		"custom column view": countView[*columns.CustomColumnInstance[M]](views.CustomColumn),
		"custom cell":        countResolver[*columns.CustomColumnCellResolvable[M], *columns.CustomColumnCellConcrete, *ctxDriver.TableCell[M]](resolvers.CustomColumnResolver),
		"tab filter view":    countView[*filters.TabFilterConcrete[M]](views.TableTabsFilter),

		// The table's actions and their buttons.
		"row action":          countResolver[*actions.ActionResolvable[*ctxTable.TableRowAction[M], *ctxTable.TableRowAction[M], M], *actions.ActionConcrete, *ctxTable.TableRowAction[M]](resolvers.BaseActionResolver),
		"bulk action":         countResolver[*actions.ActionResolvable[*ctxTable.TableBulkAction[M], *ctxTable.Table[M], M], *actions.ActionConcrete, *ctxTable.Table[M]](resolvers.BaseActionResolver),
		"header action":       countResolver[*actions.ActionResolvable[*ctxTable.Table[M], *ctxTable.Table[M], M], *actions.ActionConcrete, *ctxTable.Table[M]](resolvers.BaseActionResolver),
		"grouped actions":     countResolver[*tableactions.RowGroupedActionsResolvable[M], *tableactions.RowGroupedActionsConcrete, *ctxTable.TableRowAction[M]](resolvers.GroupedActionResolver),
		"row action button":   countResolver[*blocks.ButtonResolvable[*ctxTable.TableRowAction[M]], *blocks.ButtonConcrete, *ctxTable.TableRowAction[M]](resolvers.ButtonResolver),
		"table action button": countResolver[*blocks.ButtonResolvable[*ctxTable.Table[M]], *blocks.ButtonConcrete, *ctxTable.Table[M]](resolvers.ButtonResolver),

		// Pages and widgets.
		"table page":       countResolver[*pages.PanelTablePage[M], *pages.PanelPageInstance, *ctxPanel.PanelPage](resolvers.TablePanelPageResolver),
		"form page":        countResolver[*pages.PanelFormPage[M], *pages.PanelPageInstance, *ctxPanel.PanelPage](resolvers.FormPanelPageResolver),
		"record form page": countResolver[*pages.PanelFormRecordPage[M], *pages.PanelPageInstance, *ctxPanel.PanelPageRecord[M]](resolvers.RecordFormPanelPageResolver),
		"record page base": countResolver[*pages.PanelPageResolvable[*ctxPanel.PanelPageRecord[M]], *pages.PanelPageConcrete, *ctxPanel.PanelPageRecord[M]](resolvers.BasePanelPageResolver),
		"table widget":     countResolver[*tablewidget.TableWidgetResolvable[M], *tablewidget.TableWidgetInstance, *ctxWidget.Widget](resolvers.TableWidgetResolver),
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
