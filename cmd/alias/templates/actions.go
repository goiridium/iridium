package templates

import "github.com/iridiumgo/iridium/core/collections"

var ActionAliasImportTemplate = collections.SetOf[string](
	"github.com/iridiumgo/iridium/core/resource",
)

var ActionAliasTemplate = `
type RecordActionContext = *context.RecordActionContext[{{.QualifiedTypeName}}]
type ActionContext = *context.ActionContext

func RecordAction(name string) *action.ActionResolvable[*context.RecordActionContext[{{.QualifiedTypeName}}]] {
	return action.NewRecordAction[{{.QualifiedTypeName}}](name)
}

func Action(name string) *action.ActionResolvable[*context.ActionContext] {
	return action.NewAction(name)
}
`
