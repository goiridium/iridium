package templates

type TemplateConfig struct {
	Name     string
	Template string
	Imports  []string
}

var AllTemplates = map[string]*TemplateConfig{
	"form": {
		Name:     "form",
		Template: FormAliasTemplate,
		Imports:  FormAliasImportTemplate,
	},
	"filter": {
		Name:     "filter",
		Template: FilterAliasTemplate,
		Imports:  FilterAliasImportTemplate,
	},
	"table": {
		Name:     "table",
		Template: TableAliasTemplate,
		Imports:  TableAliasImportTemplate,
	},
	"action": {
		Name:     "action",
		Template: ActionAliasTemplate,
		Imports:  ActionAliasImportTemplate,
	},
	"resource": {
		Name:     "resource",
		Template: ResourceAliasTemplate,
		Imports:  ResourceAliasImportTemplate,
	},
	"page": {
		Name:     "page",
		Template: PageAliasTemplate,
		Imports:  PageAliasImportTemplate,
	},
	"general": {
		Name:     "general",
		Template: GeneralAliasTemplate,
		Imports:  GeneralAliasImportTemplate,
	},
}

var TemplateGroups = map[string][]string{
	"resource": {"form", "table", "action", "filter", "resource", "page", "general"},
}
