package field

type BaseFormFieldLayoutConcrete struct {
	BaseFormFieldConcrete
	GridColumnMap map[string]int
	Fields        []IFormField
}

func NewBaseFormFieldLayoutConcrete(name string) *BaseFormFieldLayoutConcrete {
	return &BaseFormFieldLayoutConcrete{
		BaseFormFieldConcrete: *NewBaseFormFieldConcrete(name),
	}
}
