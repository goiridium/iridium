package field

type BaseFormFieldLayoutConcrete struct {
	BaseFormFieldConcrete
	GridColumnMap map[string]int
	Fields        []IField
	FieldsMap     map[string]IField
}

func NewBaseFormFieldLayoutConcrete(name string) *BaseFormFieldLayoutConcrete {
	return &BaseFormFieldLayoutConcrete{
		BaseFormFieldConcrete: *NewBaseFormFieldConcrete(name),
	}
}

func (g *BaseFormFieldLayoutConcrete) GetFields() []IField {
	return g.Fields
}
func (g *BaseFormFieldLayoutConcrete) GetFieldMap() map[string]IField {
	return g.FieldsMap
}

func (g *BaseFormFieldLayoutConcrete) SetFields(fields []IField) {
	g.Fields = fields
}

func (g *BaseFormFieldLayoutConcrete) SetFieldMap(fieldsMap map[string]IField) {
	g.FieldsMap = fieldsMap
}
