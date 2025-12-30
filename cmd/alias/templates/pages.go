package templates

var PageAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/resource",
}

var PageAliasTemplate = `

func EditPage() *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return FormRecordPage("Create", "/{id}/edit", GetJobForm(), arraydriver.NewArrayDriver[models.Job](&jobs)).
		Title("Edit Job").
		Description("Define a new jov and save it to your interal array.").
		ActionCallback(func(model *models.Job, ctx *context.FormSubmitContext[models.Job]) error {
			driver := arraydriver.NewArrayDriver[models.Job](&jobs)
			driver.Update(model)
			return nil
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
