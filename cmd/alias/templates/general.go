package templates

var GeneralAliasImportTemplate = []string{
	"github.com/goiridium/iridium/bootstrap/batch",
	"github.com/goiridium/iridium/core/collections",
}

var GeneralAliasTemplate = `

// Pair is a shorthand for collections.Pair[string,string].
type Pair = collections.Pair[string, string]

func init() {
	batch.RegisterUserType[{{.QualifiedTypeName}}]()
}
`
