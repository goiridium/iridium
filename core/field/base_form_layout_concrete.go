package field

type BaseFormFieldLayoutConcrete struct {
	BaseFormFieldConcrete
	GridColumnMap map[string]int
	Fields        []IFormField
}
