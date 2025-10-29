package templates

type TemplateConfig struct {
	Name     string
	Template string
	Imports  []string // Change from *collections.Set[string] to []string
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
	"rule": {
		Name:     "rules",
		Template: RuleAliasTemplate,
		Imports:  RuleAliasImportTemplate,
	},
	"resource": {
		Name:     "resource",
		Template: ResourceAliasTemplate,
		Imports:  ResourceAliasImportTemplate,
	},
}

var TemplateGroups = map[string][]string{
	"resource": {"form", "table", "action", "filter", "resource", "rule"},
}
