package templates

var PageAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/resource",
}

var PageAliasTemplate = `

func ListPage(l *table2.TableDefinition[{{.QualifiedTypeName}}]) *page.IPanelPage {

}

func ViewPage() page.IPanelPage {
	return panel.NewPanelFormRecordPage[models.Job]("view", "/{id}/view", GetJobForm().Disabled(), arraydriver.NewArrayDriver[models.Job](&jobs))
}

func CreatePage(f *form.FormDefinition[{{.QualifiedTypeName}}]) page.IPanelPage {
	return panel.NewPanelFormPage[models.Job]("Create", "/create", f).
		Title("Create {{.QualifiedTypeName}}").
		Description("Define a new {{.QualifiedTypeName}} and commit it to storage.").
		ActionCallback(func(model *models.Job, ctx *page.FormSubmitContext[models.Job]) error {
			_, err := ctx.Driver.Create(model)
			return err
		})
}

func EditPage(f *form.FormDefinition[{{.QualifiedTypeName}}]) page.IPanelPage {
	return FormRecordPage("Create", "/{id}/edit", f, arraydriver.NewArrayDriver[models.Job](&jobs)).
		Title("Edit {{.QualifiedTypeName}}").
		Description("Editing a {{.QualifiedTypeName}}.").
		ActionCallback(func(model *models.Job, ctx *page.FormSubmitContext[models.Job]) error {
			_, err := ctx.Driver.Update(model)
			return err
		})
}

func TablePage() *panel.PanelTablePage[{{.QualifiedTypeName}}] {

}

func FormPage() *panel.PanelFormPage[{{.QualifiedTypeName}}] {

}

func FormRecordPage(name string, slug string, f *form.FormDefinition[T], driver driver.IDriver[T]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return panel.NewPanelFormRecordPage[{{.QualifiedTypeName}}](name, slug, f, driver)
}

type {{.TypeName}}Resource = resource.IResource[{{.QualifiedTypeName}}]
func Resource(name string) *resource.BaseResource[{{.QualifiedTypeName}}] {
	return resource.NewResource[{{.QualifiedTypeName}}](name)
}
`
