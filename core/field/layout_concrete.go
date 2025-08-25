package field

type BaseConcreteFieldLayout struct {
	BaseConcreteField
	Fields  []Field
	Columns map[string]int
}
