package templates

var PageAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/resource",
	"github.com/iridiumgo/iridium/core/table",
	"github.com/iridiumgo/iridium/core/page/panel",
	"github.com/iridiumgo/iridium/core/page",
	"github.com/iridiumgo/iridium/core/form",
	"github.com/iridiumgo/iridium/core/context/ctxDriver",
	"github.com/iridiumgo/iridium/core/context/ctxPanel",
	"github.com/iridiumgo/iridium/core/table",
	"github.com/iridiumgo/iridium/core/enum",
	"github.com/iridiumgo/iridium/core/action/actions",
	"github.com/iridiumgo/iridium/core/driver",
}

var PageAliasTemplate = `
/*#########*/
/*# Pages #*/
/*#########*/

// Action constructs a header-level action button on a panel page.  Use
// for actions that operate at the page scope rather than per-row (e.g.
// "Export all", "Refresh").  For per-record actions use RecordAction.
func Action(name string) *actions.ActionResolvable[*ctxPanel.PanelPage, *ctxPanel.PanelPage, {{.QualifiedTypeName}}] {
	return page.NewHeaderActionResolvable[{{.QualifiedTypeName}}](name)
}

// RecordAction constructs an action button bound to a single record's
// page (View / Edit).  The action's callback receives a context that
// has the record loaded — useful for "Approve", "Archive", etc.
func RecordAction(name string, d driver.IDriver[{{.QualifiedTypeName}}]) *actions.ActionResolvable[*ctxPanel.PanelPageRecord[{{.QualifiedTypeName}}], *ctxPanel.PanelPageRecord[{{.QualifiedTypeName}}], {{.QualifiedTypeName}}] {
	// Driver is set to nil. This will be set by the pages required driver.
	return page.NewHeaderRecordActionResolvable[{{.QualifiedTypeName}}](name, d)
}

// ListPage is the canonical "list of records" page — pre-configured
// table page with the resource's table, sensible defaults, and a wide
// content size.  Pass through .HeaderActions / .HeaderWidgets / etc.
// to customize further.
func ListPage(t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.PanelTablePage[{{.QualifiedTypeName}}] {
	return PanelTablePage("List", t).
		Title("{{.TypeName}}").
		Description("List of {{.TypeName}}s").
		ContentSize(enum.PageSize6Xl)
}

// ViewPage is the read-only detail page for a single record.  The form
// is disabled so submit fires don't mutate the record — use ViewPage
// when you want users to inspect a record without editing it (audit
// trails, public profiles, etc.).
func ViewPage(f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return PanelFormRecordPage("View",  f.Disabled()).
		Title("{{.TypeName}}").
		Description("View {{.TypeName}} details.")
}

// CreatePage is the "new record" form.  If the form doesn't have a
// custom Action set, the framework wires the driver's Create method
// as the default — which is what most resources want.  Override with
// f.Action(...) before passing in to do something custom on save.
func CreatePage(f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormPage[{{.QualifiedTypeName}}] {
	if f.FormHooksArr.Action == nil {
		f.Action(func(model *{{.QualifiedTypeName}}, ctx *ctxForm.FormSubmit[{{.QualifiedTypeName}}]) error {
			_, err := ctx.Driver.Create(model)
			return err
		})
	}	
	return PanelFormPage("Create",  f).
		Title("Create {{.TypeName}}").
		Description("Define a new {{.TypeName}}.")
		
}

// EditPage is the form page for modifying an existing record.  Like
// CreatePage, the framework wires the driver's Update method as the
// default Action when the form hasn't customized one.  The page lives
// at /{id}/edit and the form's Fill loads the record by ID
// automatically.
func EditPage(f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	if f.FormHooksArr.Action == nil {
		f.Action(func(model *{{.QualifiedTypeName}}, ctx *ctxForm.FormSubmit[{{.QualifiedTypeName}}]) error {
			_, err := ctx.Driver.Update(model)
			return err
		})
	}
	return PanelFormRecordPage("Edit", f).
		Title("Edit {{.TypeName}}").
		Description("Editing a {{.TypeName}}.")
}

func PanelTablePage(name string, t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.PanelTablePage[{{.QualifiedTypeName}}] {
	return panel.NewPanelTablePage[{{.QualifiedTypeName}}](name, name, t)
}

func PanelFormPage(name string, f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormPage[{{.QualifiedTypeName}}] {
	return panel.NewPanelFormPage[{{.QualifiedTypeName}}](name, name, f)
}

func PanelFormRecordPage(name string, f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return panel.NewPanelFormRecordPage[{{.QualifiedTypeName}}](name, "/{id}/" + name, f)
}

func FormPage(name string, f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.FormPage[{{.QualifiedTypeName}}] {
	return panel.NewFormPage[{{.QualifiedTypeName}}](name, name, f)
}

func TablePage(name string, t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.TablePage[{{.QualifiedTypeName}}] {
	return panel.NewTablePage[{{.QualifiedTypeName}}](name, name, t)
}
`
