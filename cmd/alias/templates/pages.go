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
	"github.com/iridiumgo/iridium/core/context",
	"github.com/iridiumgo/iridium/core/driver",
}

var PageAliasTemplate = `
/*#########*/
/*# Pages #*/
/*#########*/
func Action(name string) *actions.ActionResolvable[*ctxPanel.PanelPage, *ctxPanel.PanelPage, {{.QualifiedTypeName}}] {
	return page.NewHeaderActionResolvable[{{.QualifiedTypeName}}](name)
}

func RecordAction(name string, d driver.IDriver[{{.QualifiedTypeName}}]) *actions.ActionResolvable[*ctxPanel.PanelPageRecordContext[{{.QualifiedTypeName}}], *ctxPanel.PanelPageRecordContext[{{.QualifiedTypeName}}], {{.QualifiedTypeName}}] {
	// Driver is set to nil. This will be set by the pages required driver.
	return page.NewHeaderRecordActionResolvable[{{.QualifiedTypeName}}](name, d)
}

func ListPage(t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.PanelTablePage[{{.QualifiedTypeName}}] {
	return TablePage("List", t).
		Title("{{.TypeName}}").
		Description("List of {{.TypeName}}s").
		ContentSize(enum.PageSize6Xl)
}

func ViewPage(f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return FormRecordPage("View",  f.Disabled()).
		Title("{{.TypeName}}").
		Description("View {{.TypeName}} details.")
}

func CreatePage(f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormPage[{{.QualifiedTypeName}}] {
	return FormPage("Create",  f.
		Action(func(model *{{.QualifiedTypeName}}, ctx *ctxForm.FormSubmit[{{.QualifiedTypeName}}]) error {
			_, err := ctx.Driver.Create(model)
			return err
		})).
		Title("Create {{.TypeName}}").
		Description("Define a new {{.TypeName}}.")
		
}

func EditPage(f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return FormRecordPage("Edit", f.
		Action(func(model *{{.QualifiedTypeName}}, ctx *ctxForm.FormSubmit[{{.QualifiedTypeName}}]) error {
			_, err := ctx.Driver.Update(model)
			return err
		})).
		Title("Edit {{.TypeName}}").
		Description("Editing a {{.TypeName}}.")
}

func TablePage(name string, t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.PanelTablePage[{{.QualifiedTypeName}}] {
	return panel.NewPanelTablePage[{{.QualifiedTypeName}}](name, name, t)
}

func FormPage(name string, f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormPage[{{.QualifiedTypeName}}] {
	return panel.NewPanelFormPage[{{.QualifiedTypeName}}](name, name, f)
}

func FormRecordPage(name string, f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return panel.NewPanelFormRecordPage[{{.QualifiedTypeName}}](name, "/{id}/" + name, f)
}
`
