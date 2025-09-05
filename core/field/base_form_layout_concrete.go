package field

type BaseFormFieldLayoutConcrete struct {
	BaseFormFieldConcrete
	Fields  []IFormField
	Columns map[string]int
}
