package templates

var GeneralAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/bootstrap/batch",
}

var GeneralAliasTemplate = `
func init() {
	batch.RegisterUserType[{{.QualifiedTypeName}}]()
}
`
