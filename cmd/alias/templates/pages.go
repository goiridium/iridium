package templates

var PageAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/resource",
	"github.com/iridiumgo/iridium/core/table",
	"github.com/iridiumgo/iridium/core/page/panel",
	"github.com/iridiumgo/iridium/core/context/ctxPage",
	"github.com/iridiumgo/iridium/core/form",
	"github.com/iridiumgo/iridium/core/context/ctxDriver",
	"github.com/iridiumgo/iridium/core/table",
	"github.com/iridiumgo/iridium/core/enum",
}

var PageAliasTemplate = `

func ListPage(t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.PanelTablePage[{{.QualifiedTypeName}}] {
	return TablePage("view", "", t).
		Title("{{.QualifiedTypeName}}").
		ContentSize(enum.PageSize6Xl)
}

func ViewPage(f *form.FormDefinition[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return FormRecordPage("view", "/{id}/view", f.Disabled()).
		Title("{{.QualifiedTypeName}}")
}

func CreatePage(f *form.FormDefinition[{{.QualifiedTypeName}}]) *panel.PanelFormPage[{{.QualifiedTypeName}}] {
	return FormPage("Create", "/create", f).
		Title("Create {{.QualifiedTypeName}}").
		Description("Define a new {{.QualifiedTypeName}} and commit it to storage.").
		ActionCallback(func(model *models.Job, ctx *ctxPage.FormSubmitContext[models.Job]) error {
			_, err := ctx.Driver.Create(model)
			return err
		})
}

func EditPage(f *form.FormDefinition[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return FormRecordPage("Create", "/{id}/edit", f).
		Title("Edit {{.QualifiedTypeName}}").
		Description("Editing a {{.QualifiedTypeName}}.").
		ActionCallback(func(model *models.Job, ctx *ctxPage.FormSubmitContext[models.Job]) error {
			_, err := ctx.Driver.Update(model)
			return err
		})
}

func TablePage(name string, slug string, t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.PanelTablePage[{{.QualifiedTypeName}}] {
	return panel.NewPanelTablePage[models.Job](name, slug, t)
}

func FormPage(name string, slug string, f *form.FormDefinition[{{.QualifiedTypeName}}]) *panel.PanelFormPage[{{.QualifiedTypeName}}] {
	return panel.NewPanelFormPage[{{.QualifiedTypeName}}](name, slug, f)
}

func FormRecordPage(name string, slug string, f *form.FormDefinition[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return panel.NewPanelFormRecordPage[{{.QualifiedTypeName}}](name, slug, f)
}
`
