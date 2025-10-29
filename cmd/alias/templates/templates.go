package templates

type TemplateConfig struct {
	Name     string
	Template string
	Imports  []string // Change from *collections.Set[string] to []string
}

var AllTemplates = map[string]*TemplateConfig{
	"forms": {
		Name:     "forms",
		Template: FormAliasTemplate,
		Imports:  FormAliasImportTemplate,
	},
	"filters": {
		Name:     "filters",
		Template: FilterAliasTemplate,
		Imports:  FilterAliasImportTemplate,
	},
	"tables": {
		Name:     "tables",
		Template: TableAliasTemplate,
		Imports:  TableAliasImportTemplate,
	},
	"actions": {
		Name:     "actions",
		Template: ActionAliasTemplate,
		Imports:  ActionAliasImportTemplate,
	},
	"rules": {
		Name:     "rules",
		Template: RuleAliasTemplate,
		Imports:  RuleAliasImportTemplate,
	},
	"resources": {
		Name:     "resources",
		Template: ResourceAliasTemplate,
		Imports:  ResourceAliasImportTemplate,
	},
}

var TemplateGroups = map[string][]string{
	"resource": {"forms", "tables", "actions"},
}
