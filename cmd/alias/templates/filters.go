package templates

var FilterAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/table/filter",
}

var FilterAliasTemplate = `
// Filters

func TextFilter(name string) *filter.TextFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}[{{.QualifiedTypeName}}]] {
	return filter.NewTextFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}[{{.QualifiedTypeName}}]](name)
}

//func DateFilter(name string) *filter.DateFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}[{{.QualifiedTypeName}}]] {
//	return filter.NewDateFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}[{{.QualifiedTypeName}}]](name)
//}
//
//func TabFilter(name string) *filter.TabFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}[{{.QualifiedTypeName}}]] {
//	return filter.NewTabFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}[{{.QualifiedTypeName}}]]("status")
//}
//
//func SwitchFilter(name string) *filter.SwitchFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}[{{.QualifiedTypeName}}]] {
//	return filter.NewSwitchFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}[{{.QualifiedTypeName}}]](name)
//}
`
