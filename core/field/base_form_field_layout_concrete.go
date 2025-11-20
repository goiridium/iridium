package field

type BaseFormFieldLayoutConcrete struct {
	BaseFormFieldConcrete
	GridColumnMap map[string]int
	Fields        []IFormField
	FieldsMap     map[string]IFormField
}

func NewBaseFormFieldLayoutConcrete(name string) *BaseFormFieldLayoutConcrete {
	return &BaseFormFieldLayoutConcrete{
		BaseFormFieldConcrete: *NewBaseFormFieldConcrete(name),
	}
}

func (g *BaseFormFieldLayoutConcrete) GetFields() []IFormField {
	return g.Fields
}
func (g *BaseFormFieldLayoutConcrete) GetFieldMap() map[string]IFormField {
	return g.FieldsMap
}
