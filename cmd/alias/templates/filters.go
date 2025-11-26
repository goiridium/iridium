package templates

var FilterAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/table/filter",
}

var FilterAliasTemplate = `
// Filters

func TextFilter(name string) *filter.TextFilterConcrete[*{{.QualifiedTypeName}}] {
	return filter.NewTextFilterConcrete[*{{.QualifiedTypeName}}](name)
}

func DateFilter(name string) *filter.DateFilterConcrete[*{{.QualifiedTypeName}}] {
	return filter.NewDateFilterConcrete[*{{.QualifiedTypeName}}](name)
}

func TabFilter(name string) *filter.TabFilterConcrete[*{{.QualifiedTypeName}}] {
	return filter.NewTabFilterConcrete[*{{.QualifiedTypeName}}]("status")
}

func SwitchFilter(name string) *filter.SwitchFilterConcrete[*{{.QualifiedTypeName}}] {
	return filter.NewSwitchFilterConcrete[{{.QualifiedTypeName}}](name)
}
`
