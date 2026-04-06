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
func Action(name string) *actions.ActionResolvable[*ctxPanel.PanelPage, *ctxPanel.PanelPage, {{.QualifiedTypeName}}] {
	return page.NewHeaderActionResolvable[{{.QualifiedTypeName}}](name)
}

func RecordAction(name string, d driver.IDriver[{{.QualifiedTypeName}}]) *actions.ActionResolvable[*ctxPanel.PanelPageRecord[{{.QualifiedTypeName}}], *ctxPanel.PanelPageRecord[{{.QualifiedTypeName}}], {{.QualifiedTypeName}}] {
	// Driver is set to nil. This will be set by the pages required driver.
	return page.NewHeaderRecordActionResolvable[{{.QualifiedTypeName}}](name, d)
}

func ListPage(t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.PanelTablePage[{{.QualifiedTypeName}}] {
	return PanelTablePage("List", t).
		Title("{{.TypeName}}").
		Description("List of {{.TypeName}}s").
		ContentSize(enum.PageSize6Xl)
}

func ViewPage(f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return PanelFormRecordPage("View",  f.Disabled()).
		Title("{{.TypeName}}").
		Description("View {{.TypeName}} details.")
}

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
