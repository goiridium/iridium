package templates

var GeneralAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/bootstrap/batch",
	"github.com/iridiumgo/iridium/core/collections",
}

var GeneralAliasTemplate = `

// Pair is a shorthand for collections.Pair[string,string].
type Pair = collections.Pair[string, string]

func init() {
	batch.RegisterUserType[{{.QualifiedTypeName}}]()
}
`
