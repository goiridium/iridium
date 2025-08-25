package field

type BaseConcreteFormFieldLayout struct {
	BaseConcreteFormField
	Fields  []FormField
	Columns map[string]int
}
