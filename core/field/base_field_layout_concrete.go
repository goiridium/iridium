package field

type BaseFieldLayoutConcrete struct {
	*BaseFieldConcrete
	Fields  []IField
	Columns map[string]int
}
