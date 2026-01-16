package templates

var ResourceAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/resource",
}

var ResourceAliasTemplate = `
/*############*/
/*# Resource #*/
/*############*/
type {{.TypeName}}Resource = resource.IResource[{{.QualifiedTypeName}}]
func Resource(name string) *resource.BaseResource[{{.QualifiedTypeName}}] {
	return resource.NewResource[{{.QualifiedTypeName}}](name)
}
`
