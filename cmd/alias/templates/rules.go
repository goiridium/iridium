package templates

var RuleAliasImportTemplate = []string{
	"github.com/iridiumgo/iridium/core/rules",
}

var RuleAliasTemplate = `
/*#########*/
/*# Rules #*/
/*#########*/
func Custom(fn rules.CustomValidationCallback[{{.QualifiedTypeName}}]) rules.CustomRule[{{.QualifiedTypeName}}] {
	return rules.Custom(fn)
}

func CustomArr(fn rules.CustomArrValidationCallback[{{.QualifiedTypeName}}]) rules.CustomRule[{{.QualifiedTypeName}}] {
	return rules.CustomArr(fn)
}
`
