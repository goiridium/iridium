package rules

var RuleRegistry = map[string]map[string]string{
	"bool":    BoolRules,
	"array":   ArrayRules,
	"general": GeneralRules,
	"date":    DateRules,
	"string":  StringRules,
	"number":  NumberRules,
}
