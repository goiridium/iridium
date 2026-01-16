package templates

var FilterAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/table/filter",
}

var FilterAliasTemplate = `
/*###########*/
/*# Filters #*/
/*###########*/
func TextFilter(name string) *filter.TextFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTextFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

func TimeFilter(name string) *filter.TimeFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewTimeFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

//func TabFilter(name string) *filter.TabFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
//	return filter.NewTabFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}]("status")
//}

func SwitchFilter(name string) *filter.SwitchFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewSwitchFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}

func SelectFilter(name string) *filter.SelectFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}] {
	return filter.NewSelectFilterConcrete[{{.QualifiedTypeName}}, {{.Option3}}](name)
}
`
