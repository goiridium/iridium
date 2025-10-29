package templates

import "github.com/iridiumgo/iridium/core/collections"

var ResourceAliasImportTemplate = collections.SetOf[string](
	"github.com/iridiumgo/iridium/core/resource",
)

var ResourceAliasTemplate = `
type {{.TypeName}}Resource = resource.IResource[{{.QualifiedTypeName}}]
func Resource(name string) *resource.BaseResource[{{.QualifiedTypeName}}] {
	return resource.NewResource[{{.QualifiedTypeName}}](name)
}
`
