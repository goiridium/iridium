package overrides_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/bootstrap/views"
	iridiumconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/context/ctxwidget"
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
func countResolver[T any, M any, C ctxbase.CustomContext](name string) func() int64 {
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
func countView[U any](name views.Name[U]) func() int64 {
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
			columns.NewText[guarded]("Name"),
			columns.NewBadge[guarded]("Status"),
			columns.NewIcon[guarded]("Kind").Icon(icons.Building),
			columns.NewImage[guarded]("Logo"),
			columns.NewSelect[guarded]("Mode").Options(guardedOptions),
			columns.NewCustom[guarded]("Extra").Component(templ.Raw(`<span>extra</span>`)),
		).
		Filters(filters.NewTab[guarded]("Status").Tabs(guardedOptions)).
		HeaderActions(tableactions.NewHeaderAction[guarded]("add").
			Callback(func(*ctxtable.Table[guarded]) error { return nil })).
		BulkActions(tableactions.NewBulkAction[guarded]("verify").
			Callback(func(*ctxtable.TableBulkAction[guarded]) error { return nil })).
		RowActions(tableactions.NewRowAction[guarded]("open").
			Callback(func(*ctxtable.TableRowAction[guarded]) error { return nil })).
		GroupedActions(tableactions.NewRowGroupedActions[guarded]().
			MenuActions(actions.NewMenuAction[*ctxtable.TableRowAction[guarded], guarded]("archive").
				Callback(func(*ctxtable.TableRowAction[guarded]) error { return nil })))
}

func guardedForm(d *slicedriver.SliceDriver[guarded]) *form.FormDefinitionResolvable[guarded] {
	return form.New[guarded](d).
		Schema(
			layout.NewGrid[guarded]("Main").Schema(
				fields.NewInput[guarded]("Name"),
				fields.NewSelect[guarded]("Kind").Options(guardedOptions),
				fields.NewSelect[guarded]("Mode").Options(guardedOptions).Native(),
				fields.NewRadio[guarded]("Choice").Options(guardedOptions),
			),
			layout.NewCard[guarded]("Details").Schema(
				fields.NewTextArea[guarded]("Notes"),
				fields.NewSwitch[guarded]("Active"),
			),
			layout.NewFieldSet[guarded]("Look").Schema(
				fields.NewColor[guarded]("Colour"),
				fields.NewRange[guarded]("Score"),
			),
			tabs.NewTabContainer[guarded]("Tabs").Schema(
				tabs.NewTab[guarded]("Dates").Schema(
					fields.NewTime[guarded]("Founded"),
				),
			),
			repeater.NewRepeater[guarded]("Items").Schema(
				fields.NewInput[guarded]("Label"),
			),
			repeater.NewKeyValue[guarded]("Attributes"),
		).
		Action(func(*ctxform.FormSubmit[guarded]) error { return nil })
}

func guardedWizardForm(d *slicedriver.SliceDriver[guarded]) *form.FormDefinitionResolvable[guarded] {
	return form.New[guarded](d).
		Schema(
			wizard.NewWizard[guarded]("Wizard").Schema(
				wizard.NewWizardStep[guarded]("Files").Schema(
					fields.NewFileUpload[guarded]("Logo").Path("logos"),
					fields.NewCustom[guarded]("Extra").Component(templ.Raw(`<span>extra</span>`)),
				),
			),
		).
		Action(func(*ctxform.FormSubmit[guarded]) error { return nil })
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
	app, err := iridium.NewApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app.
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
					HeaderWidgets(tablewidget.New("table", guardedTable(d))),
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
		"input field":       countResolver[*fields.InputResolvable[M], *fields.InputConcrete, *ctxform.Field[M]](resolvers.InputResolver),
		"select field":      countResolver[*fields.SelectResolvable[M], *fields.SelectConcrete, *ctxform.Field[M]](resolvers.SelectResolver),
		"native select":     countResolver[*fields.SelectResolvable[M], *fields.SelectNativeConcrete, *ctxform.Field[M]](resolvers.SelectNativeResolver),
		"radio field":       countResolver[*fields.RadioResolvable[M], *fields.RadioConcrete, *ctxform.Field[M]](resolvers.RadioResolver),
		"text area":         countResolver[*fields.TextAreaResolvable[M], *fields.TextAreaConcrete, *ctxform.Field[M]](resolvers.TextAreaResolver),
		"switch field":      countResolver[*fields.SwitchResolvable[M], *fields.SwitchConcrete, *ctxform.Field[M]](resolvers.SwitchResolver),
		"colour field":      countResolver[*fields.ColorResolvable[M], *fields.ColorConcrete, *ctxform.Field[M]](resolvers.ColorResolver),
		"time field":        countResolver[*fields.TimeResolvable[M], *fields.TimeConcrete, *ctxform.Field[M]](resolvers.TimeResolver),
		"range field":       countResolver[*fields.RangeResolvable[M], *fields.RangeConcrete, *ctxform.Field[M]](resolvers.RangeResolver),
		"file upload":       countResolver[*fields.FileUploadResolvable[M], *fields.FileUploadConcrete, *ctxform.Field[M]](resolvers.FileUploadResolver),
		"file upload setup": countResolver[*nested.FileUploadConfigResolvable[M], *nested.FileUploadConfigConcrete, *ctxform.Field[M]](resolvers.FileUploadConfigResolver),
		"custom field":      countResolver[*fields.CustomResolvable[M], *fields.CustomConcrete, *ctxform.Field[M]](resolvers.CustomResolver),
		"field base":        countResolver[*field.BaseFieldResolvable[M], *field.BaseFieldConcrete, *ctxform.Field[M]](resolvers.BaseFieldResolver),
		"form field base":   countResolver[*field.BaseFormFieldResolvable[M], *field.BaseFormFieldConcrete, *ctxform.Field[M]](resolvers.BaseFormFieldResolver),
		"layout base":       countResolver[*field.BaseFormFieldLayoutResolvable[M], *field.BaseFormFieldLayoutConcrete, *ctxform.Field[M]](resolvers.BaseFormFieldLayoutResolver),
		"grid":              countResolver[*layout.GridResolvable[M], *layout.GridConcrete, *ctxform.Field[M]](resolvers.GridResolver),
		"card":              countResolver[*layout.CardResolvable[M], *layout.CardConcrete, *ctxform.Field[M]](resolvers.CardResolver),
		"field set":         countResolver[*layout.FieldSetResolvable[M], *layout.FieldSetConcrete, *ctxform.Field[M]](resolvers.FieldSetResolver),
		"tabs":              countResolver[*tabs.TabContainerResolvable[M], *tabs.TabContainerConcrete, *ctxform.Field[M]](resolvers.TabContainerResolver),
		"tab":               countResolver[*tabs.TabResolvable[M], *tabs.TabConcrete, *ctxform.Field[M]](resolvers.TabResolver),
		"repeater":          countResolver[*repeater.RepeaterResolvable[M], *repeater.RepeaterConcrete, *ctxform.Field[M]](resolvers.RepeaterResolver),
		"repeater card":     countResolver[*repeater.RepeaterCardResolvable[M], *repeater.RepeaterCardConcrete, *ctxform.Field[M]](resolvers.RepeaterCardResolver),
		"key-value":         countResolver[*repeater.KeyValueResolvable[M], *repeater.KeyValueConcrete, *ctxform.Field[M]](resolvers.KeyValueResolver),
		"wizard":            countResolver[*wizard.WizardResolvable[M], *wizard.WizardConcrete, *ctxform.Field[M]](resolvers.WizardResolver),
		"wizard step":       countResolver[*wizard.WizardStepResolvable[M], *wizard.WizardStepConcrete, *ctxform.Field[M]](resolvers.WizardStepResolver),

		// The form.
		"form definition": countResolver[*form.FormDefinitionResolvable[M], *form.FormDefinitionConcrete[M], *ctxform.FormSubmit[M]](resolvers.FormDefinitionResolver),
		"form":            countResolver[*form.FormResolvable[M], *form.FormConcrete, *ctxform.FormSubmit[M]](resolvers.FormResolverFill),

		// The table, its columns and filter.
		"table":              countResolver[*table.TableResolvable[M], *table.TableConcrete[M], *ctxdriver.Column](resolvers.TableResolver),
		"table rows":         countResolver[*table.TableResolvable[M], *table.TableInstance, *ctxdriver.Column](resolvers.TableResolverList),
		"column base":        countResolver[*column.ColumnResolvable[M], *column.ColumnConcrete[M], *ctxdriver.Column](resolvers.BaseColumnResolver),
		"column base cell":   countResolver[*column.ColumnConcrete[M], *column.ColumnInstance[M], *ctxdriver.TableCell[M]](resolvers.BaseColumnResolver),
		"column cell":        countResolver[*column.ColumnCellResolvable[M], *column.ColumnCellConcrete[M], *ctxdriver.TableCell[M]](resolvers.TableCellResolver),
		"text column":        countResolver[*columns.TextColumnResolvable[M], *columns.TextColumnConcrete[M], *ctxdriver.Column](resolvers.TextColumnResolver),
		"text column cell":   countResolver[*columns.TextColumnConcrete[M], *columns.TextColumnInstance[M], *ctxdriver.TableCell[M]](resolvers.TextColumnResolver),
		"text column view":   countView[*columns.TextColumnInstance[M]](views.TextColumn),
		"text cell":          countResolver[*columns.TextColumnCellResolvable[M], *columns.TextColumnCellConcrete, *ctxdriver.TableCell[M]](resolvers.TextColumnResolver),
		"badge column":       countResolver[*columns.BadgeColumnResolvable[M], *columns.BadgeColumnConcrete[M], *ctxdriver.Column](resolvers.BadgeColumnResolver),
		"badge column cell":  countResolver[*columns.BadgeColumnConcrete[M], *columns.BadgeColumnInstance[M], *ctxdriver.TableCell[M]](resolvers.BadgeColumnResolver),
		"badge column view":  countView[*columns.BadgeColumnInstance[M]](views.BadgeColumn),
		"badge cell":         countResolver[*columns.BadgeColumnCellResolvable[M], *columns.BadgeColumnCellConcrete, *ctxdriver.TableCell[M]](resolvers.BadgeColumnResolver),
		"icon column":        countResolver[*columns.IconColumnResolvable[M], *columns.IconColumnConcrete[M], *ctxdriver.Column](resolvers.IconColumnResolver),
		"icon column cell":   countResolver[*columns.IconColumnConcrete[M], *columns.IconColumnInstance[M], *ctxdriver.TableCell[M]](resolvers.IconColumnResolver),
		"icon column view":   countView[*columns.IconColumnInstance[M]](views.IconColumn),
		"icon cell":          countResolver[*columns.IconColumnCellResolvable[M], *columns.IconColumnCellConcrete, *ctxdriver.TableCell[M]](resolvers.IconColumnResolver),
		"image column":       countResolver[*columns.ImageColumnResolvable[M], *columns.ImageColumnConcrete[M], *ctxdriver.Column](resolvers.ImageColumnResolver),
		"image column cell":  countResolver[*columns.ImageColumnConcrete[M], *columns.ImageColumnInstance[M], *ctxdriver.TableCell[M]](resolvers.ImageColumnResolver),
		"image column view":  countView[*columns.ImageColumnInstance[M]](views.ImageColumn),
		"image cell":         countResolver[*columns.ImageColumnCellResolvable[M], *columns.ImageColumnCellConcrete, *ctxdriver.TableCell[M]](resolvers.ImageColumnResolver),
		"select column":      countResolver[*columns.SelectColumnResolvable[M], *columns.SelectColumnConcrete[M], *ctxdriver.Column](resolvers.SelectColumnResolver),
		"select column cell": countResolver[*columns.SelectColumnConcrete[M], *columns.SelectColumnInstance[M], *ctxdriver.TableCell[M]](resolvers.SelectColumnResolver),
		"select column view": countView[*columns.SelectColumnInstance[M]](views.SelectColumn),
		"custom column":      countResolver[*columns.CustomColumnResolvable[M], *columns.CustomColumnConcrete[M], *ctxdriver.Column](resolvers.CustomColumnResolver),
		"custom column cell": countResolver[*columns.CustomColumnConcrete[M], *columns.CustomColumnInstance[M], *ctxdriver.TableCell[M]](resolvers.CustomColumnResolver),
		"custom column view": countView[*columns.CustomColumnInstance[M]](views.CustomColumn),
		"custom cell":        countResolver[*columns.CustomColumnCellResolvable[M], *columns.CustomColumnCellConcrete, *ctxdriver.TableCell[M]](resolvers.CustomColumnResolver),
		"tab filter view":    countView[*filters.TabFilterConcrete[M]](views.TableTabsFilter),

		// The table's actions and their buttons.
		"row action":          countResolver[*actions.ActionResolvable[*ctxtable.TableRowAction[M], *ctxtable.TableRowAction[M], M], *actions.ActionConcrete, *ctxtable.TableRowAction[M]](resolvers.BaseActionResolver),
		"bulk action":         countResolver[*actions.ActionResolvable[*ctxtable.TableBulkAction[M], *ctxtable.Table[M], M], *actions.ActionConcrete, *ctxtable.Table[M]](resolvers.BaseActionResolver),
		"header action":       countResolver[*actions.ActionResolvable[*ctxtable.Table[M], *ctxtable.Table[M], M], *actions.ActionConcrete, *ctxtable.Table[M]](resolvers.BaseActionResolver),
		"grouped actions":     countResolver[*tableactions.RowGroupedActionsResolvable[M], *tableactions.RowGroupedActionsConcrete, *ctxtable.TableRowAction[M]](resolvers.GroupedActionResolver),
		"row action button":   countResolver[*blocks.ButtonResolvable[*ctxtable.TableRowAction[M]], *blocks.ButtonConcrete, *ctxtable.TableRowAction[M]](resolvers.ButtonResolver),
		"table action button": countResolver[*blocks.ButtonResolvable[*ctxtable.Table[M]], *blocks.ButtonConcrete, *ctxtable.Table[M]](resolvers.ButtonResolver),

		// Pages and widgets.
		"table page":       countResolver[*pages.PanelTablePage[M], *pages.PanelPageInstance, *ctxpanel.PanelPage](resolvers.TablePanelPageResolver),
		"form page":        countResolver[*pages.PanelFormPage[M], *pages.PanelPageInstance, *ctxpanel.PanelPage](resolvers.FormPanelPageResolver),
		"record form page": countResolver[*pages.PanelFormRecordPage[M], *pages.PanelPageInstance, *ctxpanel.PanelPageRecord[M]](resolvers.RecordFormPanelPageResolver),
		"record page base": countResolver[*pages.PanelPageResolvable[*ctxpanel.PanelPageRecord[M]], *pages.PanelPageConcrete, *ctxpanel.PanelPageRecord[M]](resolvers.BasePanelPageResolver),
		"table widget":     countResolver[*tablewidget.TableWidgetResolvable[M], *tablewidget.TableWidgetInstance, *ctxwidget.Widget](resolvers.TableWidgetResolver),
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
