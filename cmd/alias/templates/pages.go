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

// Action constructs a header-level action button on a panel page.
func Action(name string) *actions.ActionResolvable[*ctxPanel.PanelPage, *ctxPanel.PanelPage, {{.QualifiedTypeName}}] {
	return page.NewHeaderActionResolvable[{{.QualifiedTypeName}}](name)
}

// RecordAction constructs an action button bound to a single record page. The
// callback receives a context with the record loaded. Pass a static driver or
// use DriverFn when the driver depends on the active route scope.
func RecordAction(name string, drivers ...driver.IDriver[{{.QualifiedTypeName}}]) *actions.ActionResolvable[*ctxPanel.PanelPageRecord[{{.QualifiedTypeName}}], *ctxPanel.PanelPageRecord[{{.QualifiedTypeName}}], {{.QualifiedTypeName}}] {
	return page.NewHeaderRecordActionResolvable[{{.QualifiedTypeName}}](name, drivers...)
}

// ListPage is a preconfigured "List" page for a table. Used as scaffolding for the end user.
func ListPage(t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.PanelTablePage[{{.QualifiedTypeName}}] {
	return PanelTablePage("List", t).
		Title("{{.TypeName}}").
		Description("List of {{.TypeName}}s").
		ContentSize(enum.PageSize6Xl)
}

// ViewPage is a preconfigured read-only detail page for a single record. It
// disables its own copy of f, so f can also build the edit and create pages.
func ViewPage(f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return PanelFormRecordPage("View", f.Copy().Disabled()).
		Title("{{.TypeName}}").
		Operation(enum.FormOperationView.String()).
		PageTabHidden().
		Description("View {{.TypeName}} details.")
}

// CreatePage is a preconfigured "Create" page for a new record. Without an
// Action on f, its own copy of f saves the record.
func CreatePage(f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormPage[{{.QualifiedTypeName}}] {
	f = f.Copy()
	if f.FormHooksArr.Action == nil {
		f.Action(func(ctx *ctxForm.FormSubmit[{{.QualifiedTypeName}}]) error {
			_, err := ctx.Save()
			return err
		})
	}	
	return PanelFormPage("Create",  f).
		Title("Create {{.TypeName}}").
		Operation(enum.FormOperationCreate.String()).
		Description("Define a new {{.TypeName}}.")
		
}

// EditPage is a preconfigured "Edit" page for a single record. Without an
// Action on f, its own copy of f saves the record.
func EditPage(f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	f = f.Copy()
	if f.FormHooksArr.Action == nil {
		f.Action(func(ctx *ctxForm.FormSubmit[{{.QualifiedTypeName}}]) error {
			_, err := ctx.Save()
			return err
		})
	}
	return PanelFormRecordPage("Edit", f).
		Title("Edit {{.TypeName}}").
		PageTabHidden().
		Operation(enum.FormOperationEdit.String()).
		Description("Editing a {{.TypeName}}.")
}

// PanelCustomPage is a custom page apart of your panel.
// CustomPages require you to provide a templ component inside of their .Content() method
// in order to display custom fields.
// If your custom page requires network routes, feel free to use the CustomRoutes
// method apart of PanelCustomPage. That will subclass a new route under the proper middleware & mux for this page
func PanelCustomPage(name string) *panel.CustomPanelPage{
	return panel.NewCustomPanelPage(name,name)
}

// PanelNavGroup creates a navigation-only group that can be configured before
// it is registered with a panel.
func PanelNavGroup(name string) *panel.PanelNavGroup {
	return panel.NewPanelNavGroup(name)
}

// PanelNavLink creates a sidebar link with no backing page or route. Links can
// be used directly or beneath PanelNavGroup. Call FullURL() when the URL must
// be used verbatim instead of prefixed with the panel path.
func PanelNavLink(name string, url string) *panel.PanelNavLink {
	return panel.NewPanelNavLink(name, url)
}

// PanelTablePage is a table page apart of a panel.
func PanelTablePage(name string, t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.PanelTablePage[{{.QualifiedTypeName}}] {
	return panel.NewPanelTablePage[{{.QualifiedTypeName}}](name, name, t)
}

// PanelFormPage is a form page that does not have an underlying record associated it, as contracts to a PanelFormRecordPage.
// An example would be say, a "Settings" page that edits a singleton config struct rather than a database record.
func PanelFormPage(name string, f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormPage[{{.QualifiedTypeName}}] {
	return panel.NewPanelFormPage[{{.QualifiedTypeName}}](name, name, f)
}

// PanelFormRecordPage creates a conventional /{id}/{name} record page. Use
// RecordParam to give the record parameter a domain name. Route is only needed
// to opt into a non-conventional pattern; NestedPages composes child-resource
// pages beneath this page without joining its SubPages tab strip.
func PanelFormRecordPage(name string, f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.PanelFormRecordPage[{{.QualifiedTypeName}}] {
	return panel.NewPanelFormRecordPage[{{.QualifiedTypeName}}](name, "/{id}/" + name, f)
}

// FormPage creates a new FormPage outside of a panel.
func FormPage(name string, f *form.FormDefinitionResolvable[{{.QualifiedTypeName}}]) *panel.FormPage[{{.QualifiedTypeName}}] {
	return panel.NewFormPage[{{.QualifiedTypeName}}](name, name, f)
}

// TablePage creates a new TablePage outside of a Panel.
func TablePage(name string, t *table.TableDefinition[{{.QualifiedTypeName}}]) *panel.TablePage[{{.QualifiedTypeName}}] {
	return panel.NewTablePage[{{.QualifiedTypeName}}](name, name, t)
}
`
