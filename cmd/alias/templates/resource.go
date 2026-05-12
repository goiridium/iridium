package templates

var ResourceAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/resource",
}

var ResourceAliasTemplate = `
/*############*/
/*# Resource #*/
/*############*/
type {{.TypeName}}Resource = resource.IResource[{{.QualifiedTypeName}}]

// Resource constructs the top-level admin section for {{.QualifiedTypeName}}.
// Chain .Driver(...), .Pages(...), and .Navigation*(...) to wire up the
// data source, the pages users navigate (List/Create/Edit/View), and the
// sidebar entry.  See core/resource/resource.go for the full setter list.
func Resource(name string) *resource.BaseResource[{{.QualifiedTypeName}}] {
	return resource.NewResource[{{.QualifiedTypeName}}](name)
}
`
